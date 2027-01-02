package command

import (
	"container/list"
	"errors"
	"log/slog"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/ssalvatori/zbot-telegram/repository"
)

var (
	//DisabledCommands list with commands that have to be ignored
	DisabledCommands []string
	//DefinitionCommands list of commands related to definitions
	DefinitionCommands []string
	//ErrNextCommand the command couldn't perform any actions.
	ErrNextCommand = errors.New("no action in command")
	//ErrInternalError internal error
	ErrInternalError = errors.New("internal zbot error")
	//ErrLearnDisabledChannel learn commands are disabled for a channel
	ErrLearnDisabledChannel = errors.New("Definitions commands disabled for this channel")
	//DisableLearnChannels list of channels where learn modules won't be working
	DisableLearnChannels []string
	//LearnCommandList list of modules part of learn command
	DefinitionCommandList = []string{
		"learn",
		"find",
		"who",
		"get",
		"last",
		"lock",
		"rand",
		"stats",
		"top",
		"forget",
		"append",
		"search",
	}
)

// CommandsList list of commandElement
// CommandsList represents a list of commands.
type CommandsList struct {
	List *list.List
}

type CommandElement struct {
	command   zbotCommand
	CmdString string
}

// Setup initail setup
func Setup() {
	sort.Strings(DefinitionCommandList)
}

func NewCommandElement(cmdString string, command zbotCommand) *CommandElement {
	return &CommandElement{
		command:   command,
		CmdString: cmdString,
	}
}

// ProcessText runs the wrapped command against msg.
func (c *CommandElement) ProcessCommand(msg string, u repository.User, channelID uint, channelName string, private bool) (string, error) {
	return c.command.ProcessText(msg, u, channelID, channelName, private, true)
}

// EntryCommand is implemented by commands that produce more than one output
// message (e.g. /logs, which sends one message per log entry).
type EntryCommand interface {
	Entries(text string, u repository.User, channelID uint, channelName string, private bool, isCommand bool) ([]string, error)
}

// ProcessCommandEntries runs the wrapped command and returns its output as a
// list of messages to send separately. Commands that do not implement
// EntryCommand fall back to ProcessCommand and return a single message.
func (c *CommandElement) ProcessCommandEntries(msg string, u repository.User, channelID uint, channelName string, private bool) ([]string, error) {
	if ec, ok := c.command.(EntryCommand); ok {
		return ec.Entries(msg, u, channelID, channelName, private, true)
	}
	out, err := c.command.ProcessText(msg, u, channelID, channelName, private, true)
	if err != nil {
		return nil, err
	}
	return []string{out}, nil
}

// ShowHelp returns the wrapped command's help message.
func (c *CommandElement) ShowHelp(args ...string) string { return c.command.ShowHelp(args...) }

// ShowDescription returns the wrapped command's description.
func (c *CommandElement) ShowDescription() string { return c.command.ShowDescription() }

// Chain add a command to the list of command
func (cmdList *CommandsList) Chain(cmdDefinition string, cmd any) *CommandsList {

	newCommand := &CommandElement{
		command:   cmd.(zbotCommand),
		CmdString: cmdDefinition,
	}

	cmdList.List.PushBack(newCommand)
	return cmdList
}

// Run commands against a msg for a given user
func (cmdList *CommandsList) Run(cmd string, msg string, user repository.User, channel repository.Channel, channelName string, private bool) string {
	var output string
	var err error

	slog.Debug("Running command", "cmd", cmd, "channelId", channel.ID, "channelName", channelName, "private", private)

	for e := cmdList.List.Front(); e != nil; e = e.Next() {
		output, err = e.Value.(*CommandElement).command.ProcessText(msg, user, channel.ID, channelName, private, false)
		if err != nil {
			if errors.Is(err, ErrNextCommand) {
				continue
			}
			if errors.Is(err, ErrLearnDisabledChannel) {
				return "Definition modules are been disabled for this channel!"
			}
			return "Error, try again later"
		}
		return output
	}

	return output
}

// zbotCommand interface to be implemented by each command
type zbotCommand interface {
	ProcessText(text string, username repository.User, channelID uint, channelName string, private bool, isCommand bool) (string, error)
	ShowHelp(args ...string) string
	ShowDescription() string
}

// GetTerms transform Definition array into an array of term
func GetTerms(items []repository.Definition) []string {
	var terms []string
	for _, item := range items {
		if item.Term != "" {
			terms = append(terms, item.Term)
		}
	}
	return terms
}

// SetDisabledCommands get the disabled commands from binary json
/*
func SetDisabledCommands(dataBinaryContent []byte) {
	var c []string
	err := json.Unmarshal(dataBinaryContent, &c)

	if err != nil {
		log.Debug("No disabled commands")
		return
	}

	DisabledCommands = c
	sort.Strings(DisabledCommands)
}
*/

// GetCommandName this will parse the text and return the commands
func GetCommandName(text string) string {
	commandPattern := regexp.MustCompile(`^!(\S*)\s*.*`)
	commandName := ""
	if commandPattern.MatchString(text) {
		cmd := commandPattern.FindStringSubmatch(text)
		commandName = strings.ToLower(cmd[1])
	}
	return commandName
}

// IsCommandDisabled check if a command is in the disable list
func IsCommandDisabled(commandName string) bool {
	slog.Debug("checking if command is disabled", "command", commandName)
	return slices.Contains(DisabledCommands, commandName)
}

// CheckLearnCommandOnChannel check if channel is in list of channel where learn commands should be disabled
func CheckLearnCommandOnChannel(channel string) bool {
	slog.Debug("checking if learn commands are disabled for channel", "channel", channel, "disabled_channels", DisableLearnChannels)
	return slices.Contains(DisableLearnChannels, channel)
}

func IsDefinitionCommand(commandName string) bool {
	slog.Debug("checking if is definition's command", "command", commandName)
	return slices.Contains(DefinitionCommandList, commandName)
}
