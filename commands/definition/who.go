package command_definition

import (
	"errors"
	"fmt"
	"regexp"

	"log/slog"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/ssalvatori/zbot-telegram/utils"
)

const WhoHelpMessage = "!who <term> - get information about a term"
const WhoDescription = "Get information about a term"

// WhoCommand definition
type WhoCommand struct {
	Db          repository.DefinitionRepository
	HelpMessage string
}

// SetDb set db connection if the module need it
func (handler *WhoCommand) SetDb(db repository.DefinitionRepository) {
	handler.Db = db
}

// ShowHelp returns the help message for the command.
func (handler *WhoCommand) ShowHelp(args ...string) string { return WhoHelpMessage }
func (handler *WhoCommand) ShowDescription() string        { return WhoDescription }

// ProcessText run command
func (handler *WhoCommand) ProcessText(text string, user repository.User, channelID uint, channelName string, private bool, isCommand bool) (string, error) {

	if private {
		return "", command.ErrNextCommand
	}

	commandPattern := regexp.MustCompile(`^!who\s(\S*)$`)

	if commandPattern.MatchString(text) {
		if command.CheckLearnCommandOnChannel(channelName) {
			return "", command.ErrLearnDisabledChannel
		}

		term := commandPattern.FindStringSubmatch(text)
		item := repository.Definition{
			Term: term[1],
		}
		Item, err := handler.Db.Get(item.Term, channelID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return "", fmt.Errorf("definition [%s] not found", item.Term)
			}
			slog.Error("who get error", "err", err)
			return "", command.ErrInternalError
		}

		err = handler.Db.IncreaseHits(Item.ID)
		if err != nil {
			slog.Error("who increase hits error", "err", err)
			return "", command.ErrInternalError
			// if !errors.Is(err, db.ErrInternalError) {
			// 	return "Internal Error, check logs", nil
			// }
		}

		return fmt.Sprintf("[%s] by [%s] on [%v] hits [%d]", Item.Term, Item.Author, utils.ConvertToDateToUTC(Item.UpdatedAt), Item.Hits), nil
	}

	return "", command.ErrNextCommand
}
