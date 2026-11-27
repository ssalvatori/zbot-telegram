package command_definition

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
)

const FindHelpMessage = "!find <text> - find _terms_ whose meaning contains <text>."
const FindDescription = "Find terms whose meaning contains the specified text."

// FindCommand definition
type FindCommand struct {
	Db          repository.DefinitionRepository
	HelpMessage string
}

var findLimit = 10

// ShowHelp returns the help message for the command.
func (handler *FindCommand) ShowHelp(args ...string) string { return FindHelpMessage }
func (handler *FindCommand) ShowDescription() string        { return FindDescription }

// ProcessText run command
func (handler *FindCommand) ProcessText(text string, user repository.User, channelID uint, channelName string, private bool, isCommand bool) (string, error) {

	if private {
		return "", command.ErrNextCommand
	}

	commandPattern := regexp.MustCompile(`^!find\s(\S*)`)

	if commandPattern.MatchString(text) {
		if command.CheckLearnCommandOnChannel(channelName) {
			return "", command.ErrLearnDisabledChannel
		}
		term := commandPattern.FindStringSubmatch(text)
		results, err := handler.Db.Find(term[1], channelID, findLimit)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return fmt.Sprintf("[%s] wasn't found in the content of any definition", term[1]), nil
			}
			return "", command.ErrInternalError
		}
		return strings.Join(command.GetTerms(results), " "), nil
	}
	return "", command.ErrNextCommand
}
