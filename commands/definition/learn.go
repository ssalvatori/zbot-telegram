package command_definition

import (
	"fmt"
	"regexp"

	"log/slog"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
)

const LearnHelpMessage = "!learn <term> <meaning> - learn a <term> with <meaning>; duplicate terms receive a numeric suffix"
const LearnDescription = "Learn a new term with its meaning."

// LearnCommand defintion
type LearnCommand struct {
	Db repository.DefinitionRepository
}

// ShowHelp returns the help message for the command.
func (handler *LearnCommand) ShowHelp(args ...string) string { return LearnHelpMessage }
func (handler *LearnCommand) ShowDescription() string        { return LearnDescription }

// ProcessText Run module
func (handler *LearnCommand) ProcessText(text string, user repository.User, channelID uint, channelName string, private bool, isCommand bool) (string, error) {

	if private {
		return "", command.ErrNextCommand
	}

	commandPattern := regexp.MustCompile(`(?s)^!learn\s(\S*)\s(.*)`)

	if commandPattern.MatchString(text) {
		// nowDate := time.Now().Format("2006-01-02")
		if command.CheckLearnCommandOnChannel(channelName) {
			return "", command.ErrLearnDisabledChannel
		}
		term := commandPattern.FindStringSubmatch(text)
		def := repository.Definition{
			Term:    term[1],
			Meaning: term[2],
			Author:  fmt.Sprintf("%s!%s@telegram.bot", user.Username, user.Ident),
			// Date:    nowDate,
			ChannelID: channelID,
		}
		usedTerm, err := handler.Db.Set(def)
		if err != nil {
			slog.Error("learn db error", "err", err)
			return "", err
		}
		return fmt.Sprintf("[%s] - [%s]", usedTerm, def.Meaning), nil
	}

	return "", command.ErrNextCommand
}
