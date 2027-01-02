package command

import (
	"container/list"
	"errors"
	"testing"

	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
)

// userTest is shared by every command test and must not be mutated.
var userTest = repository.User{
	Username: "ssalvatori",
	Ident:    "stefano",
	Host:     "localhost",
}

// assertCommandError checks ProcessText's error against a sentinel, any error, or no error.
func assertCommandError(t *testing.T, err error, wantErr error, wantAnyErr bool) {
	t.Helper()
	switch {
	case wantErr != nil:
		assert.ErrorIs(t, err, wantErr)
	case wantAnyErr:
		assert.Error(t, err)
	default:
		assert.NoError(t, err)
	}
}

// disableLearn marks testchat as learn-disabled for the duration of the test.
func disableLearn(t *testing.T) {
	t.Helper()
	DisableLearnChannels = []string{"testchat"}
	t.Cleanup(func() { DisableLearnChannels = nil })
}

type fakeCommand struct {
	output string
	err    error
}

func (f *fakeCommand) ShowHelp(args ...string) string { return "fake help" }

func (f *fakeCommand) ShowDescription() string { return "fake description" }

func (f *fakeCommand) ProcessText(text string, user repository.User, channelID uint, channelName string, private bool, isCommand bool) (string, error) {
	return f.output, f.err
}

func TestCommandElementProcessText(t *testing.T) {
	elem := NewCommandElement("/ping", &fakeCommand{output: "pong"})

	out, err := elem.ProcessCommand("ping", userTest, 1, "chat", true)

	assert.NoError(t, err)
	assert.Equal(t, "pong", out)
}

func TestCommandElementProcessTextError(t *testing.T) {
	elem := NewCommandElement("/ping", &fakeCommand{err: ErrNextCommand})

	_, err := elem.ProcessCommand("ping", userTest, 1, "chat", true)

	assert.ErrorIs(t, err, ErrNextCommand)
}

type fakeEntryCommand struct {
	entries []string
	err     error
}

func (f *fakeEntryCommand) ShowHelp(args ...string) string { return "fake help" }

func (f *fakeEntryCommand) ShowDescription() string { return "fake description" }

func (f *fakeEntryCommand) ProcessText(text string, user repository.User, channelID uint, channelName string, private bool, isCommand bool) (string, error) {
	return "", ErrNextCommand
}

func (f *fakeEntryCommand) Entries(text string, user repository.User, channelID uint, channelName string, private bool, isCommand bool) ([]string, error) {
	return f.entries, f.err
}

func TestCommandElementProcessCommandEntries(t *testing.T) {
	elem := NewCommandElement("/logs", &fakeEntryCommand{entries: []string{"a", "b", "c"}})

	entries, err := elem.ProcessCommandEntries("/logs", userTest, 1, "chat", true)

	assert.NoError(t, err)
	assert.Equal(t, []string{"a", "b", "c"}, entries)
}

func TestCommandElementProcessCommandEntriesFallback(t *testing.T) {
	// Commands that do not implement EntryCommand fall back to a single message.
	elem := NewCommandElement("/ping", &fakeCommand{output: "pong"})

	entries, err := elem.ProcessCommandEntries("ping", userTest, 1, "chat", true)

	assert.NoError(t, err)
	assert.Equal(t, []string{"pong"}, entries)
}

func TestCommandElementProcessCommandEntriesError(t *testing.T) {
	elem := NewCommandElement("/logs", &fakeEntryCommand{err: ErrNextCommand})

	_, err := elem.ProcessCommandEntries("/logs", userTest, 1, "chat", true)

	assert.ErrorIs(t, err, ErrNextCommand)
}

func TestCommandsShowHelp(t *testing.T) {
	tests := []struct {
		name            string
		command         zbotCommand
		wantHelp        string
		wantDescription string
	}{
		{"help", &HelpCommand{}, HelpMessage, HelpDescription},
		{"ping", &PingCommand{}, PingHelpMessage, PingDescription},
		{"version", &VersionCommand{}, VersionHelpMessage, VersionDescription},
		{"external", &ExternalCommand{}, ExternalHelpMessage, ExternalDescription},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantHelp, tt.command.ShowHelp())
			assert.Equal(t, tt.wantDescription, tt.command.ShowDescription())
		})
	}
}

func TestGetTerms(t *testing.T) {
	tests := []struct {
		name  string
		items []repository.Definition
		want  []string
	}{
		{
			name:  "terms",
			items: []repository.Definition{{Term: "foo", Meaning: "bar"}, {Term: "foo2", Meaning: "bar2"}, {Term: "foo3", Meaning: "bar3"}},
			want:  []string{"foo", "foo2", "foo3"},
		},
		{name: "empty", items: []repository.Definition{}, want: nil},
		{name: "blank term skipped", items: []repository.Definition{{Term: "", Meaning: "bar"}}, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, GetTerms(tt.items))
		})
	}
}

func TestIsCommandDisabled(t *testing.T) {
	DisabledCommands = []string{"learn", "version"}
	t.Cleanup(func() { DisabledCommands = nil })

	tests := []struct {
		name    string
		command string
		want    bool
	}{
		{"disabled", "learn", true},
		{"enabled", "lock", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, IsCommandDisabled(tt.command))
		})
	}
}

func TestGetCommandName(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{"no prefix", "asdfasd", ""},
		{"command", "!hola", "hola"},
		{"lowercased", "!Learn", "learn"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, GetCommandName(tt.text))
		})
	}
}

func TestCommandsListChain(t *testing.T) {
	tests := []struct {
		name     string
		commands []string
		wantLen  int
	}{
		{"empty", nil, 0},
		{"single", []string{"one"}, 1},
		{"multiple", []string{"one", "two", "three"}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := &CommandsList{List: list.New()}
			for _, name := range tt.commands {
				l.Chain(name, &fakeCommand{})
			}
			assert.Equal(t, tt.wantLen, l.List.Len())
		})
	}
}

func TestCommandsListRun(t *testing.T) {
	tests := []struct {
		name     string
		commands []zbotCommand
		want     string
	}{
		{
			name: "first matching command wins",
			commands: []zbotCommand{
				&fakeCommand{err: ErrNextCommand},
				&fakeCommand{output: "Fake 2"},
				&fakeCommand{output: "Fake 3"},
			},
			want: "Fake 2",
		},
		{
			name:     "no command matches",
			commands: []zbotCommand{&fakeCommand{err: ErrNextCommand}},
			want:     "",
		},
		{
			name:     "learn disabled channel",
			commands: []zbotCommand{&fakeCommand{err: ErrLearnDisabledChannel}},
			want:     "Definition modules are been disabled for this channel!",
		},
		{
			name:     "internal error",
			commands: []zbotCommand{&fakeCommand{err: errors.New("some internal error")}},
			want:     "Error, try again later",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := &CommandsList{List: list.New()}
			for _, cmd := range tt.commands {
				l.Chain("cmd", cmd)
			}
			assert.Equal(t, tt.want, l.Run("cmd", "!cmd", userTest, repository.Channel{ID: 0}, "test", false))
		})
	}
}

func TestSetup(t *testing.T) {
	Setup()
	assert.IsNonDecreasing(t, DefinitionCommandList)
}

func TestCheckLearnCommandOnChannel(t *testing.T) {
	DisableLearnChannels = []string{"disabled-chat"}
	t.Cleanup(func() { DisableLearnChannels = nil })

	tests := []struct {
		name    string
		channel string
		want    bool
	}{
		{"disabled", "disabled-chat", true},
		{"enabled", "testchat", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, CheckLearnCommandOnChannel(tt.channel))
		})
	}
}
