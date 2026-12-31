// Package command implements zbot's built-in text commands.
package command

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/ssalvatori/zbot-telegram/utils"
)

const (
	// IgnoreHelpMessage describes the ignore command syntax.
	IgnoreHelpMessage = "!ignore add <username> | !ignore list | !ignore del <username> | !ignore remove-all - manage ignored users (only bot administrators)"
	// IgnoreDescription describes the ignore command.
	IgnoreDescription    = "Manage ignored users for this channel."
	ignoreDuration       = 10 * time.Minute
	ignoreAddUsage       = "Usage: !ignore add <username>"
	ignoreDelUsage       = "Usage: !ignore del <username>"
	ignoreListUsage      = "Usage: !ignore list"
	ignoreRemoveAllUsage = "Usage: !ignore remove-all"
)

var ignorePattern = regexp.MustCompile(`(?i)^!ignore(?:\s+(.*))?$`)

// IgnoreCommand manages channel-scoped ignored users.
type IgnoreCommand struct {
	Db       repository.IgnoreListRepository
	IsAdmin  func(userID int64) bool
	IsExempt func(username string) bool
}

var _ zbotCommand = (*IgnoreCommand)(nil)

// ShowHelp returns the help message for the command.
func (handler *IgnoreCommand) ShowHelp(args ...string) string { return IgnoreHelpMessage }

// ShowDescription returns the command description.
func (handler *IgnoreCommand) ShowDescription() string { return IgnoreDescription }

// ProcessText runs an ignore subcommand for a global administrator.
func (handler *IgnoreCommand) ProcessText(text string, user repository.User, channelID uint, channelName string, private bool, isCommand bool) (string, error) {
	if !ignorePattern.MatchString(text) {
		return "", ErrNextCommand
	}
	if private {
		return "", ErrNextCommand
	}
	if handler.IsAdmin == nil || !handler.IsAdmin(user.ID) {
		return "You are not an administrator", nil
	}
	if handler.Db == nil {
		return "", ErrInternalError
	}

	args := strings.Fields(text)
	if len(args) == 1 {
		return IgnoreHelpMessage, nil
	}

	switch strings.ToLower(args[1]) {
	case "add":
		if len(args) != 3 {
			return ignoreAddUsage, nil
		}
		return handler.add(args[2], user.Username, channelID)
	case "del":
		if len(args) != 3 {
			return ignoreDelUsage, nil
		}
		return handler.del(args[2], channelID)
	case "list":
		if len(args) != 2 {
			return ignoreListUsage, nil
		}
		return handler.list(channelID)
	case "remove-all":
		if len(args) != 2 {
			return ignoreRemoveAllUsage, nil
		}
		return handler.removeAll(channelID)
	default:
		return IgnoreHelpMessage, nil
	}
}

func (handler *IgnoreCommand) add(username string, createdBy string, channelID uint) (string, error) {
	normalized, err := repository.ParseUsername(username)
	if err != nil {
		return fmt.Sprintf("Invalid username %q", username), nil
	}
	if handler.IsExempt != nil && handler.IsExempt(normalized) {
		return fmt.Sprintf("[@%s] cannot be ignored", normalized), nil
	}

	ignore, extended, err := handler.Db.IgnoreListAdd(repository.IgnoreList{
		Username:  normalized,
		CreatedBy: createdBy,
		ChannelID: channelID,
	}, ignoreDuration)
	if err != nil {
		return "", ErrInternalError
	}
	if extended {
		return fmt.Sprintf("[@%s] ignore extended until %s", ignore.Username, utils.ConvertToDateToUTC(ignore.ValidUntil)), nil
	}
	return fmt.Sprintf("[@%s] ignored until %s", ignore.Username, utils.ConvertToDateToUTC(ignore.ValidUntil)), nil
}

func (handler *IgnoreCommand) del(username string, channelID uint) (string, error) {
	normalized, err := repository.ParseUsername(username)
	if err != nil {
		return fmt.Sprintf("Invalid username %q", username), nil
	}

	if err := handler.Db.IgnoreListDelete(normalized, channelID); err != nil {
		if errors.Is(err, repository.ErrIgnoreNotFound) {
			return fmt.Sprintf("[@%s] has no active ignore in this channel", normalized), nil
		}
		return "", ErrInternalError
	}
	return fmt.Sprintf("[@%s] removed from the ignore list", normalized), nil
}

func (handler *IgnoreCommand) list(channelID uint) (string, error) {
	items, err := handler.Db.IgnoreList(channelID)
	if err != nil {
		return "", ErrInternalError
	}
	if len(items) == 0 {
		return "No ignored users for this channel.", nil
	}

	var response strings.Builder
	response.WriteString("Ignored users:\n")
	for _, ignore := range items {
		if _, err := fmt.Fprintf(&response, "- @%s - expires %s\n", ignore.Username, utils.ConvertToDateToUTC(ignore.ValidUntil)); err != nil {
			return "", fmt.Errorf("format ignore list: %w", err)
		}
	}
	return strings.TrimSuffix(response.String(), "\n"), nil
}

func (handler *IgnoreCommand) removeAll(channelID uint) (string, error) {
	if err := handler.Db.IgnoreListClear(channelID); err != nil {
		return "", ErrInternalError
	}
	return "Ignore list cleared for this channel.", nil
}
