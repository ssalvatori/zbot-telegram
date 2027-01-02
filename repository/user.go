// Package repository contains database types and interfaces.
package repository

import (
	"regexp"
	"strings"

	tele "gopkg.in/telebot.v4"
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{5,32}$`)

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

// NormalizeUsername canonicalizes a Telegram username for storage and comparison.
func NormalizeUsername(username string) string {
	username = strings.TrimSpace(username)
	username = strings.TrimPrefix(username, "@")
	return strings.ToLower(username)
}

// ParseUsername validates and canonicalizes a Telegram username.
func ParseUsername(username string) (string, error) {
	normalized := NormalizeUsername(username)
	if !usernamePattern.MatchString(normalized) {
		return "", ErrInvalidUsername
	}
	return normalized, nil
}
