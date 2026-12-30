package repository

import (
	"strings"

	tele "gopkg.in/telebot.v4"
)

// Channel represents a Telegram chat/channel stored in the database.
type Channel struct {
	ID                uint  `gorm:"primaryKey"`
	TelegramID        int64 `gorm:"uniqueIndex"`
	Name              string
	DefinitionEnabled bool  `gorm:"default:true"`
	ExternalEnabled   bool  `gorm:"default:true"`
	IgnoreEnabled     bool  `gorm:"default:true"`
	CreatedAt         int64 `gorm:"autoCreateTime"`
	Deactivate        bool  `gorm:"default:false"`
	DeactivatedAt     int64
}

// NewChannel creates a Channel using Telegram chat information.
func NewChannel(chat tele.Chat) Channel {
	return Channel{
		Name:              strings.ToLower(chat.Title),
		TelegramID:        chat.ID,
		DefinitionEnabled: true,
		ExternalEnabled:   true,
		IgnoreEnabled:     true,
		Deactivate:        false,
		DeactivatedAt:     0,
	}
}

// ChannelRepository interface for managing channels
type ChannelRepository interface {
	AddChannel(int64, string) error
	RemoveChannel(int64) (bool, error)
	ListChannels(bool) ([]Channel, error)
	GetChannel(int64) (Channel, error)
	DisableChannel(int64) (bool, error)
	EnableChannel(int64) (bool, error)
	SetIgnoreEnabled(int64, bool) (bool, error)
	CheckIfChannelExist(int64) bool
	TrackChannel(int64, string) error
}
