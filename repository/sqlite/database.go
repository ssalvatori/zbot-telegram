// Package sqlite provides the SQLite repository implementation.
package sqlite

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/ssalvatori/zbot-telegram/repository"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Database implements repository.ZbotDatabase for SQLite
type Database struct {
	DB   *gorm.DB
	File string
	*DefinitionRepository
	*IgnoreListRepository
	now func() time.Time
}

// NewDatabase creates a new SQLite database instance
func NewDatabase(file string) *Database {
	return &Database{File: file, now: time.Now}
}

func (d *Database) currentTime() time.Time {
	if d.now != nil {
		return d.now()
	}
	return time.Now()
}

func newGORMLogger(applicationLogger *slog.Logger) logger.Interface {
	logLevel := logger.Silent
	if applicationLogger.Enabled(context.Background(), slog.LevelDebug) {
		logLevel = logger.Info
	}
	return logger.NewSlogLogger(applicationLogger, logger.Config{LogLevel: logLevel})
}

// Engine returns the backend name
func (d *Database) Engine() string {
	return repository.EngineSqlite
}

// GetConnectionInfo get connection information
func (d *Database) GetConnectionInfo() string {
	return fmt.Sprintf("DB: %s", d.File)
}

// Close close connection to DB
func (d *Database) Close() {
	slog.Debug("Closing DB connection")
	if d.DB == nil {
		return
	}

	sqlDB, err := d.DB.DB()
	if err != nil {
		slog.Error("get SQL database connection error", "err", err)
		return
	}
	if err := sqlDB.Close(); err != nil {
		slog.Error("close database connection error", "err", err)
	}
}

// Init connect to sqlite db
func (d *Database) Init() error {
	slog.Info("Connecting to database", "engine", d.Engine())

	db, err := gorm.Open(sqlite.Open(d.File), &gorm.Config{
		Logger:         newGORMLogger(slog.Default()),
		TranslateError: true,
		NowFunc:        d.currentTime,
	})

	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	if db == nil {
		return errors.New("error connecting")
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get sql db: %w", err)
	}
	// SQLite allows a single writer at a time; capping open connections to 1
	// serializes access in-process and avoids SQLITE_BUSY contention.
	sqlDB.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA journal_mode = WAL",
		"PRAGMA busy_timeout = 5000",
		"PRAGMA foreign_keys = ON",
	}
	for _, pragma := range pragmas {
		if err := db.Exec(pragma).Error; err != nil {
			_ = sqlDB.Close()
			return fmt.Errorf("apply %q: %w", pragma, err)
		}
	}

	hasIgnoreEnabledColumn := db.Migrator().HasColumn(&repository.Channel{}, "IgnoreEnabled")
	err = db.AutoMigrate(&repository.Definition{}, &repository.Channel{}, &repository.IgnoreList{})
	if err != nil {
		_ = sqlDB.Close()
		return fmt.Errorf("migrate schema: %w", err)
	}

	if !hasIgnoreEnabledColumn {
		// Channels created before this flag existed start with ignore enforcement enabled.
		if err := db.Model(&repository.Channel{}).
			Where("ignore_enabled = ? OR ignore_enabled IS NULL", false).
			Update("ignore_enabled", true).Error; err != nil {
			_ = sqlDB.Close()
			return fmt.Errorf("backfill ignore enabled: %w", err)
		}
	}

	d.DB = db
	d.DefinitionRepository = NewDefinitionRepository(db)
	d.IgnoreListRepository = NewIgnoreListRepository(db)

	return nil
}

// AddChannel adds a new channel to the database
func (d *Database) AddChannel(telegramID int64, name string) error {
	if err := d.DB.Model(&repository.Channel{}).Create(&repository.Channel{
		TelegramID:        telegramID,
		Name:              name,
		DefinitionEnabled: true,
		ExternalEnabled:   true,
		IgnoreEnabled:     true,
	}).Error; err != nil {
		return fmt.Errorf("add channel %d: %w", telegramID, err)
	}
	return nil
}

// RemoveChannel deletes a channel from the database
func (d *Database) RemoveChannel(telegramID int64) (bool, error) {
	if err := d.DB.Where("telegram_id = ?", telegramID).Delete(&repository.Channel{}).Error; err != nil {
		return false, fmt.Errorf("delete channel %d: %w", telegramID, err)
	}
	return true, nil
}

// ListChannels returns all channels, optionally filtered by active status
func (d *Database) ListChannels(activeOnly bool) ([]repository.Channel, error) {
	var channels []repository.Channel
	if activeOnly {
		if err := d.DB.Model(&repository.Channel{}).Where("deactivate = ?", false).Find(&channels).Error; err != nil {
			return nil, fmt.Errorf("list active channels: %w", err)
		}
	} else {
		if err := d.DB.Model(&repository.Channel{}).Find(&channels).Error; err != nil {
			return nil, fmt.Errorf("list channels: %w", err)
		}
	}
	return channels, nil
}

// GetChannel gets a channel information from the database
func (d *Database) GetChannel(telegramID int64) (repository.Channel, error) {
	var ch repository.Channel
	if err := d.DB.Model(&repository.Channel{}).Where("telegram_id = ?", telegramID).First(&ch).Error; err != nil {
		return repository.Channel{}, fmt.Errorf("get channel %d: %w", telegramID, err)
	}
	return ch, nil
}

// DisableChannel disables a channel in the database and records when it was deactivated.
func (d *Database) DisableChannel(telegramID int64) (bool, error) {
	updates := map[string]any{
		"deactivate":     true,
		"deactivated_at": time.Now().Unix(),
	}
	if err := d.DB.Model(&repository.Channel{}).Where("telegram_id = ?", telegramID).Updates(updates).Error; err != nil {
		return false, fmt.Errorf("disable channel %d: %w", telegramID, err)
	}
	return true, nil
}

// EnableChannel enables a channel in the database and clears the deactivation timestamp.
func (d *Database) EnableChannel(channelID int64) (bool, error) {
	updates := map[string]any{
		"deactivate":     false,
		"deactivated_at": 0,
	}
	if err := d.DB.Model(&repository.Channel{}).Where("telegram_id = ?", channelID).Updates(updates).Error; err != nil {
		return false, fmt.Errorf("enable channel %d: %w", channelID, err)
	}
	return true, nil
}

// CheckIfChannelExist checks if a channel exists in the database
func (d *Database) CheckIfChannelExist(telegramID int64) bool {
	var count int64
	if err := d.DB.Model(&repository.Channel{}).Where("telegram_id = ?", telegramID).Count(&count).Error; err != nil {
		slog.Error("check if channel exist error", "err", err)
		return false
	}
	return count > 0
}
