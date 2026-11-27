package command_definition

import (
	"fmt"
	"regexp"
	"strings"

	"log/slog"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
)

// LastCommand definition
type LastCommand struct {
	Db repository.DefinitionRepository
}

// ShowHelp returns the help message for the command.
func (handler *LastCommand) ShowHelp(args ...string) string { return LastHelpMessage }
func (handler *LastCommand) ShowDescription() string        { return LastDescription }

const LastHelpMessage = "!last - get the last learned term"
const LastDescription = "Get the last learned term."
const defaultLastItems = 10

// SetDb set db connection if the module need it
func (handler *LastCommand) SetDb(db repository.DefinitionRepository) {}

// ProcessText run command
func (handler *LastCommand) ProcessText(text string, user repository.User, channelID uint, channelName string, private bool, isCommand bool) (string, error) {

	if private {
		return "", command.ErrNextCommand
	}

	commandPattern := regexp.MustCompile(`^!last$`)

	if commandPattern.MatchString(text) {
		if command.CheckLearnCommandOnChannel(channelName) {
			return "", command.ErrLearnDisabledChannel
		}
		lastItems, err := handler.Db.Last(channelID, defaultLastItems)
		if err != nil {
			slog.Error("last query error", "err", err)
			return "", err
		}
		return PrintTerms(lastItems), nil
	}
	return "", command.ErrNextCommand
}

// PrintTerms .
func PrintTerms(items []repository.Definition) string {
	keys := make([]string, 0, len(items))
	for item := range items {
		keys = append(keys, items[item].Term)
	}
	return fmt.Sprintf("[ %s ]", strings.Join(keys, " "))
}
