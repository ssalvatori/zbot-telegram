package main

import (
	"log/slog"
	"os"
	"testing"

	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/ssalvatori/zbot-telegram/zbot"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetUp(t *testing.T) {

	bot, err := setup("./zbot.conf")
	assert.NoError(t, err)
	assert.NotNil(t, bot)

}

func TestConfigFromFile(t *testing.T) {
	conf, err := zbot.LoadConfiguration("./zbot.conf")
	require.NoError(t, err)
	cfg, err := zbot.LoadConfig(conf)
	assert.NoError(t, err)
	assert.Equal(t, "./modules/", cfg.ModulesPath, "Setting module path")
	assert.Equal(t, "<TELEGRAM_TOKEN>", cfg.Token, "API TOKEN")
	assert.Equal(t, 300, cfg.IgnoreDuration, "IgnoreDuration")
	assert.Equal(t, true, cfg.Flags.Ignore, "Ignore Flags")
}

func TestSetUpConfigurationNotFound(t *testing.T) {
	bot, err := setup("/nonexistent/path/zbot.conf")
	assert.Error(t, err)
	assert.Nil(t, bot)
}

func TestSetUpNoDatabaseEngine(t *testing.T) {
	f, err := os.CreateTemp("", "zbot_nodb_*.conf")
	require.NoError(t, err)
	_, err = f.WriteString("zbot:\n  token: x\ndb:\n  engine: \"\"\n")
	require.NoError(t, err)
	defer func() { _ = os.Remove(f.Name()) }()
	_ = f.Close()

	bot, err := setup(f.Name())
	assert.ErrorIs(t, err, repository.ErrNoEngine)
	assert.Nil(t, bot)
}

// chdirTemp switches the test to a temporary working directory so setupLog
// does not create zbot.log in the repository root.
func chdirTemp(t *testing.T) {
	t.Helper()
	old, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(t.TempDir()))
	t.Cleanup(func() { _ = os.Chdir(old) })
}

func TestSetupLogLevel(t *testing.T) {
	levels := map[string]slog.Level{
		"info":  slog.LevelInfo,
		"debug": slog.LevelDebug,
		"error": slog.LevelError,
		"":      slog.LevelInfo,
	}
	for key, value := range levels {
		lvl := setupLogLevel(key)
		assert.Equal(t, value, lvl.Level(), "Setup log level for key: "+key)
	}
}

func TestSetupLog(t *testing.T) {
	chdirTemp(t)

	// Repeated calls must not panic and must reinstall the logger.
	for _, key := range []string{"info", "debug", "error", ""} {
		setupLog(key)
	}
}

func TestSetupLogWritesToFile(t *testing.T) {
	chdirTemp(t)

	setupLog("info")
	slog.Info("file log test message")

	content, err := os.ReadFile(logFileName)
	require.NoError(t, err)
	assert.Contains(t, string(content), "file log test message")
}

func TestSetupLogRedactsSensitiveKeys(t *testing.T) {
	chdirTemp(t)

	setupLog("debug")
	slog.Info("startup", "token", "123456789:AAEsecretBotToken0123456789abcdef", "file", "/secret/bot.db", "engine", "sqlite")
	slog.Info("grouped", slog.Group("auth", "token", "groupedsecret", "user", "alice"))
	slog.Debug("plain", "text", "hello world", "filename", "/etc/zbot.conf", "chat", "somechat")

	content, err := os.ReadFile(logFileName)
	require.NoError(t, err)
	got := string(content)
	assert.Contains(t, got, "token=****")
	assert.Contains(t, got, "file=****")
	assert.Contains(t, got, "text=****")
	assert.Contains(t, got, "filename=****")
	assert.Contains(t, got, "engine=sqlite")
	assert.Contains(t, got, "chat=somechat") // operational key: kept at emission, /logs export still redacts it
	assert.Contains(t, got, "auth.token=****")
	assert.Contains(t, got, "auth.user=alice")
	assert.NotContains(t, got, "AAEsecretBotToken")
	assert.NotContains(t, got, "groupedsecret")
	assert.NotContains(t, got, "/secret/bot.db")
	assert.NotContains(t, got, "/etc/zbot.conf")
	assert.NotContains(t, got, "hello world")
}

func TestRedactSensitiveAttr(t *testing.T) {
	// Sensitive keys are redacted at the top level AND inside groups.
	assert.Equal(t, slog.String("token", "****"), redactSensitiveAttr(nil, slog.String("token", "abc")))
	assert.Equal(t, slog.String("Token", "****"), redactSensitiveAttr(nil, slog.String("Token", "abc")))
	assert.Equal(t, slog.String("token", "****"), redactSensitiveAttr([]string{"auth"}, slog.String("token", "abc")))
	assert.Equal(t, slog.String("password", "****"), redactSensitiveAttr([]string{"db", "nested"}, slog.String("password", "hunter2")))
	// Non-sensitive keys pass through at any depth.
	assert.Equal(t, slog.String("user", "bob"), redactSensitiveAttr(nil, slog.String("user", "bob")))
	assert.Equal(t, slog.String("user", "bob"), redactSensitiveAttr([]string{"auth"}, slog.String("user", "bob")))
}

func TestReadConfigurationNotFound(t *testing.T) {
	_, err := zbot.LoadConfiguration("/nonexistent/path/zbot.conf")
	assert.Error(t, err)
}

func TestReadConfigurationInvalidYAML(t *testing.T) {
	f, err := os.CreateTemp("", "zbot_bad_*.conf")
	require.NoError(t, err)
	_, err = f.WriteString("not: valid: yaml: ::::\n")
	require.NoError(t, err)
	defer func() { _ = os.Remove(f.Name()) }()
	_ = f.Close()
	_, err = zbot.LoadConfiguration(f.Name())
	assert.Error(t, err)
}
