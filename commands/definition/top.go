package command_definition

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"log/slog"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
)

const TopHelpMessage = "!top <limit> - get the top terms by hits"
const TopDescription = "Get the top terms by hits"
const topMax = 20

// TopCommand definition
type TopCommand struct {
	Db repository.DefinitionRepository
}

// SetDb set db connection if the module need it
func (handler *TopCommand) SetDb(db repository.DefinitionRepository) {
	handler.Db = db
}

// ShowHelp returns the help message for the command.
func (handler *TopCommand) ShowHelp(args ...string) string { return TopHelpMessage }
func (handler *TopCommand) ShowDescription() string        { return TopDescription }

// ProcessText run command
func (handler *TopCommand) ProcessText(text string, user repository.User, channelID uint, channelName string, private bool, isCommand bool) (string, error) {

	if private {
		return "", command.ErrNextCommand
	}

	commandPattern := regexp.MustCompile(`^!top(\s+(\d+))?$`)

	if commandPattern.MatchString(text) {
		if command.CheckLearnCommandOnChannel(channelName) {
			return "", command.ErrLearnDisabledChannel
		}
		term := commandPattern.FindStringSubmatch(text)
		limit := topMax
		var err error

		if len(term) == 3 && term[2] != "" {
			limit, err = strconv.Atoi(term[2])

			if err != nil {
				slog.Error("problem converting limit", "term", term[2])
				limit = topMax
			}
		}

		if limit > topMax {
			limit = topMax
		}

		items, err := handler.Db.Top(channelID, limit)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return "no results", nil
			}
			slog.Error("top query error", "err", err)
			return "", fmt.Errorf("internal error, check logs")
		}
		return strings.Join(command.GetTerms(items), " "), nil
	}

	return "", command.ErrNextCommand

}
