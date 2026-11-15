package command_learn

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/db"
	"github.com/ssalvatori/zbot-telegram/user"

	"log/slog"
)

const SearchHelpMessage = "!search <term> - search for similar <term>"
const SearchDescription = "Search for similar terms in the database"

// SearchCommand definition
type SearchCommand struct {
	Db          db.ZbotDatabase
	HelpMessage string
}

var findSearch = 10

// ShowHelp returns the help message for the command.
func (handler *SearchCommand) ShowHelp(args ...string) string { return SearchHelpMessage }
func (handler *SearchCommand) ShowDescription() string        { return SearchDescription }

// ProcessText Run module
func (handler *SearchCommand) ProcessText(text string, user user.User, channelID int, channelName string, private bool, isCommand bool) (string, error) {

	if private {
		return "", command.ErrNextCommand
	}

	commandPattern := regexp.MustCompile(`^!search\s(\S*)`)

	if commandPattern.MatchString(text) {
		if command.CheckLearnCommandOnChannel(channelName) {
			return "", command.ErrLearnDisabledChannel
		}
		term := commandPattern.FindStringSubmatch(text)
		results, err := handler.Db.Search(term[1], uint(channelID), findSearch)
		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				return fmt.Sprintf("[%s] wasn't found in any definition", term[1]), nil
			}
			slog.Error("search error", "err", err)
			return "", fmt.Errorf("internal error, check logs")
		}
		return strings.Join(command.GetTerms(results), " "), nil
	}
	return "", command.ErrNextCommand
}
