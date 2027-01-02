package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	env "github.com/caarlos0/env/v11"
	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/ssalvatori/zbot-telegram/repository/sqlite"
	"github.com/ssalvatori/zbot-telegram/zbot"
)

// environmentVariables are the process-level settings not covered by the configuration file.
type environmentVariables struct {
	ConfigurationFile string `env:"ZBOT_CONFIG_FILE" envDefault:"./zbot.conf"`
	LogLevel          string `env:"ZBOT_LOG_LEVEL" envDefault:"info"`
}

// logFileName is the fixed name of the file that receives a copy of every
// log line in addition to the standard output.
const logFileName = "zbot.log"

// setupLogLevel configures the default slog logger for the given level name
// ("debug", "info" or "error"). Unknown values fall back to info.
func setupLogLevel(level string) *slog.LevelVar {

	logLevel := new(slog.LevelVar)
	switch level {
	case "debug":
		logLevel.Set(slog.LevelDebug)
	case "error":
		logLevel.Set(slog.LevelError)
	default:
		logLevel.Set(slog.LevelInfo)
	}
	return logLevel
}

// sensitiveLogKeys are slog attribute keys whose values are redacted to ****
// at emission time, so secrets never reach stdout or zbot.log (and therefore
// can never be exported back by /logs).
var sensitiveLogKeys = map[string]bool{
	"token": true, "secret": true, "password": true, "passwd": true,
	"dsn": true, "connection": true, "authorization": true,
	"api_key": true, "apikey": true, "file": true, "filename": true,
	"text": true, "payload": true, "message": true,
}

// redactSensitiveAttr is a slog ReplaceAttr hook that masks the values of
// sensitive attribute keys before a log record is written. It applies at
// every group nesting depth, so slog.Group("auth", "token", ...) and
// logger.WithGroup("db").Info(..., "password", ...) are redacted too.
func redactSensitiveAttr(_ []string, a slog.Attr) slog.Attr {
	if sensitiveLogKeys[strings.ToLower(a.Key)] {
		return slog.String(a.Key, "****")
	}
	return a
}

// setupLog configures the default slog logger to write to both stdout and a
// file, with the given log level.
func setupLog(level string) {
	logLevel := setupLogLevel(level)

	var w io.Writer = os.Stdout
	f, err := os.OpenFile(logFileName, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot open %s for logging: %v (logging to stdout only)\n", logFileName, err)
	} else {
		w = io.MultiWriter(os.Stdout, f)
	}

	h := slog.NewTextHandler(w, &slog.HandlerOptions{Level: logLevel, ReplaceAttr: redactSensitiveAttr})
	slog.SetDefault(slog.New(h))
}

// setup reads the configuration file and builds a ready-to-run bot from it.
func setup(configurationFile string) (*zbot.Bot, error) {
	conf, err := zbot.LoadConfiguration(configurationFile)
	if err != nil {
		return nil, fmt.Errorf("read configuration: %w", err)
	}

	cfg, err := zbot.LoadConfig(conf)
	if err != nil {
		return nil, fmt.Errorf("load configuration: %w", err)
	}

	cfg.LogFileName = logFileName

	// Create database based on configuration
	var database repository.ZbotDatabase
	if conf.Db.Engine == "" {
		return nil, repository.ErrNoEngine
	} else if conf.Db.Engine == repository.EngineSqlite {
		database = sqlite.NewDatabase(conf.Db.File)
	} else {
		return nil, fmt.Errorf("%w: %s", repository.ErrUnsupportedEngine, conf.Db.Engine)
	}

	return zbot.New(cfg, database)
}

// run is the real entry point. It returns an error instead of exiting so that
// main is the only place deciding the process exit code.
func run(ctx context.Context) error {
	envVars := environmentVariables{}
	if err := env.Parse(&envVars); err != nil {
		return fmt.Errorf("parse environment: %w", err)
	}

	setupLog(envVars.LogLevel)
	slog.Debug("environment", "cfg", fmt.Sprintf("%+v", envVars))

	bot, err := setup(envVars.ConfigurationFile)
	if err != nil {
		return err
	}

	return bot.Run(ctx)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		slog.Error("zbot stopped", "err", err)
		os.Exit(1)
	}
}
