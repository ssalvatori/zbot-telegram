package sqlite

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/ssalvatori/zbot-telegram/repository"
	"gorm.io/gorm"
)

// ChannelRepository implements repository.ChannelRepository for SQLite
type ChannelRepository struct {
	db *gorm.DB
}

// NewChannelRepository creates a new SQLite channel repository
func NewChannelRepository(db *gorm.DB) *ChannelRepository {
	return &ChannelRepository{db: db}
}

// TrackChannel tracks a channel in the database.
func (d *Database) TrackChannel(telegramID int64, name string) error {
	repo := NewChannelRepository(d.DB)
	if repo.CheckIfChannelExist(telegramID) {
		slog.Debug("Channel already exists, updating", "channel_id", telegramID, "name", name)
		if err := d.DB.Model(&repository.Channel{}).Where("telegram_id = ?", telegramID).Update("name", name).Error; err != nil {
			return fmt.Errorf("update channel %d: %w", telegramID, err)
		}
	} else {
		slog.Debug("Channel does not exist, adding new channel", "channel_id", telegramID, "name", name)
		if err := repo.AddChannel(telegramID, name); err != nil {
			return err
		}
	}
	return nil
}

// ListChannels returns all channels, optionally filtered by active status
func (r *ChannelRepository) ListChannels(activeOnly bool) ([]repository.Channel, error) {
	var channels []repository.Channel
	if activeOnly {
		if err := r.db.Model(&repository.Channel{}).Where("deactivate = ?", false).Find(&channels).Error; err != nil {
			return nil, fmt.Errorf("list active channels: %w", err)
		}
	} else {
		if err := r.db.Model(&repository.Channel{}).Find(&channels).Error; err != nil {
			return nil, fmt.Errorf("list channels: %w", err)
		}
	}
	return channels, nil
}

// AddChannel adds a new channel to the database
func (r *ChannelRepository) AddChannel(telegramID int64, name string) error {
	if err := r.db.Model(&repository.Channel{}).Create(&repository.Channel{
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
func (r *ChannelRepository) RemoveChannel(telegramID int64) (bool, error) {
	if err := r.db.Where("telegram_id = ?", telegramID).Delete(&repository.Channel{}).Error; err != nil {
		return false, fmt.Errorf("delete channel %d: %w", telegramID, err)
	}
	return true, nil
}

// GetChannel gets a channel information from the database
func (r *ChannelRepository) GetChannel(telegramID int64) (repository.Channel, error) {
	var ch repository.Channel
	if err := r.db.Model(&repository.Channel{}).Where("telegram_id = ?", telegramID).First(&ch).Error; err != nil {
		return repository.Channel{}, fmt.Errorf("get channel %d: %w", telegramID, err)
	}
	return ch, nil
}

// DisableChannel disables a channel in the database and records when it was deactivated.
func (r *ChannelRepository) DisableChannel(telegramID int64) (bool, error) {
	updates := map[string]any{
		"deactivate":     true,
		"deactivated_at": time.Now().Unix(),
	}
	if err := r.db.Model(&repository.Channel{}).Where("telegram_id = ?", telegramID).Updates(updates).Error; err != nil {
		return false, fmt.Errorf("disable channel %d: %w", telegramID, err)
	}
	return true, nil
}

// EnableChannel enables a channel in the database and clears the deactivation timestamp.
func (r *ChannelRepository) EnableChannel(channelID int64) (bool, error) {
	updates := map[string]any{
		"deactivate":     false,
		"deactivated_at": 0,
	}
	if err := r.db.Model(&repository.Channel{}).Where("telegram_id = ?", channelID).Updates(updates).Error; err != nil {
		return false, fmt.Errorf("enable channel %d: %w", channelID, err)
	}
	return true, nil
}

// SetIgnoreEnabled updates the channel flag and clears its ignore entries when disabling.
func (d *Database) SetIgnoreEnabled(telegramID int64, enabled bool) (bool, error) {
	if err := updateIgnoreEnabled(d.DB, telegramID, enabled); err != nil {
		return false, fmt.Errorf("set ignore enabled for channel %d: %w", telegramID, err)
	}
	return true, nil
}

// SetIgnoreEnabled updates the channel flag and clears its ignore entries when disabling.
func (r *ChannelRepository) SetIgnoreEnabled(telegramID int64, enabled bool) (bool, error) {
	if err := updateIgnoreEnabled(r.db, telegramID, enabled); err != nil {
		return false, fmt.Errorf("set ignore enabled for channel %d: %w", telegramID, err)
	}
	return true, nil
}

// updateIgnoreEnabled changes the flag and clears entries atomically when disabling.
func updateIgnoreEnabled(db *gorm.DB, telegramID int64, enabled bool) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var channel repository.Channel
		if err := tx.Where("telegram_id = ?", telegramID).First(&channel).Error; err != nil {
			return fmt.Errorf("get channel %d: %w", telegramID, err)
		}
		if err := tx.Model(&repository.Channel{}).
			Where("id = ?", channel.ID).
			Update("ignore_enabled", enabled).Error; err != nil {
			return fmt.Errorf("update ignore enabled for channel %d: %w", telegramID, err)
		}
		if !enabled {
			if err := tx.Where("channel_id = ?", channel.ID).
				Delete(&repository.IgnoreList{}).Error; err != nil {
				return fmt.Errorf("clear ignore list for channel %d: %w", telegramID, err)
			}
		}
		return nil
	})
}

// CheckIfChannelExist checks if a channel exists in the database
func (r *ChannelRepository) CheckIfChannelExist(telegramID int64) bool {
	var count int64
	if err := r.db.Model(&repository.Channel{}).Where("telegram_id = ?", telegramID).Count(&count).Error; err != nil {
		slog.Error("check if channel exist error", "err", err)
		return false
	}
	return count > 0
}
