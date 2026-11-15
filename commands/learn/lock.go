package command_learn

import (
	"fmt"
	"regexp"

	"log/slog"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/db"
	"github.com/ssalvatori/zbot-telegram/user"
)

const LockHelpMessage = "!lock <term> - lock a <term> to prevent modifications"
const LockDescription = "Lock a term to prevent modifications."

// LockCommand definition
type LockCommand struct {
	Db          db.ZbotDatabase
	HelpMessage string
}

// ShowHelp returns the help message for the command.
func (handler *LockCommand) ShowHelp(args ...string) string { return LockHelpMessage }
func (handler *LockCommand) ShowDescription() string        { return LockDescription }

// ProcessText run command
func (handler *LockCommand) ProcessText(text string, user user.User, channelID int, channelName string, private bool, isCommand bool) (string, error) {

	if private {
		return "", command.ErrNextCommand
	}

	commandPattern := regexp.MustCompile(`^!lock\s(\S*)$`)

	if commandPattern.MatchString(text) {
		if command.CheckLearnCommandOnChannel(channelName) {
			return "", command.ErrLearnDisabledChannel
		}
		term := commandPattern.FindStringSubmatch(text)
		def := db.Definition{
			Author:    user.Username,
			Term:      term[1],
			ChannelID: uint(channelID),
		}
		err := handler.Db.Lock(def)
		if err != nil {
			slog.Error("lock error", "err", err)
			return "", err
		}
		return fmt.Sprintf("[%s] locked", def.Term), nil
	}

	return "", command.ErrNextCommand
}
