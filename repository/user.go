// Package repository contains database types and interfaces.
package repository

import (
	"strings"

	tele "gopkg.in/telebot.v4"
)

// User identifies a Telegram user for command processing.
type User struct {
	ID       int64
	Username string
	Ident    string
	Host     string
}

// NewUser builds a user from a Telegram sender. A nil sender returns a zero-value User.
func NewUser(sender *tele.User) User {
	user := User{}
	if sender == nil {
		return user
	}
	user.ID = sender.ID
	user.Ident = strings.ToLower(sender.FirstName)

	if sender.Username != "" {
		user.Username = strings.ToLower(sender.Username)
	} else {
		user.Username = strings.ToLower(sender.FirstName)
	}

	return user
}

// UserIgnore represents a user that is temporarily ignored.
type UserIgnore struct {
	Username   string
	CreatedAt  int64 `gorm:"autoCreateTime"`
	ValidUntil int64
	CreatedBy  string
	ChannelID  uint
}

// UserIgnoreRepository defines persistence operations for ignored users.
type UserIgnoreRepository interface {
	UserIgnoreList() ([]UserIgnore, error)
	UserCheckIgnore(username string, channelID uint) bool
	UserCleanupIgnorelist() error
	UserIgnoreInsert(username string, durationSeconds int, createdBy string, channelID uint) error
}
