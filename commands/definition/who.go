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

var whoPattern = regexp.MustCompile(`^!who\s(\S*)$`)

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

	if err := privateGuard(private); err != nil {
		return "", err
	}

	if whoPattern.MatchString(text) {
		if err := channelGuard(channelName); err != nil {
			return "", err
		}

		term := whoPattern.FindStringSubmatch(text)
		item := repository.Definition{
			Term: term[1],
		}
		Item, err := handler.Db.Get(item.Term, channelID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return fmt.Sprintf("Definition [%s] not found", item.Term), nil
			}
			slog.Error("who get error", "err", err)
			return "", command.ErrInternalError
		}

		return fmt.Sprintf("[%s] by [%s] on [%v] hits [%d]", Item.Term, Item.Author, utils.ConvertToDateToUTC(Item.UpdatedAt), Item.Hits), nil
	}

	return "", command.ErrNextCommand
}
