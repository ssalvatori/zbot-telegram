package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"
	tele "gopkg.in/telebot.v4"
)

func TestNewChannel(t *testing.T) {
	tests := []struct {
		name     string
		chat     tele.Chat
		wantName string
	}{
		{
			name:     "basic channel",
			chat:     tele.Chat{ID: -100, Title: "TestGroup"},
			wantName: "testgroup",
		},
		{
			name:     "already lowercase title",
			chat:     tele.Chat{ID: -200, Title: "mychannel"},
			wantName: "mychannel",
		},
		{
			name:     "uppercase title",
			chat:     tele.Chat{ID: -300, Title: "LOUDCHANNEL"},
			wantName: "loudchannel",
		},
		{
			name:     "mixed case with spaces",
			chat:     tele.Chat{ID: -400, Title: "My Cool Channel"},
			wantName: "my cool channel",
		},
		{
			name:     "empty title",
			chat:     tele.Chat{ID: -500, Title: ""},
			wantName: "",
		},
		{
			name:     "positive chat id",
			chat:     tele.Chat{ID: 12345, Title: "PrivateChat"},
			wantName: "privatechat",
		},
		{
			name:     "zero id",
			chat:     tele.Chat{ID: 0, Title: "Zero"},
			wantName: "zero",
		},
		{
			name:     "special characters in title",
			chat:     tele.Chat{ID: -600, Title: "C++ & Go!"},
			wantName: "c++ & go!",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch := NewChannel(tt.chat)

			assert.Equal(t, uint(0), ch.ID, "ID should be zero before persistence")
			assert.Equal(t, tt.chat.ID, ch.TelegramID, "TelegramID should match chat.ID")
			assert.Equal(t, tt.wantName, ch.Name, "Name should be lowercased")
			assert.True(t, ch.DefinitionEnabled, "DefinitionEnabled should default to true")
			assert.True(t, ch.ExternalEnabled, "ExternalEnabled should default to true")
			assert.True(t, ch.IgnoreEnabled, "IgnoreEnabled should default to true")
			assert.False(t, ch.Deactivate, "Deactivate should default to false")
			assert.Equal(t, int64(0), ch.DeactivatedAt, "DeactivatedAt should be zero")
			assert.Equal(t, int64(0), ch.CreatedAt, "CreatedAt should be zero before persistence")
		})
	}
}

func TestNewChannelDefaults(t *testing.T) {
	ch := NewChannel(tele.Chat{ID: -1, Title: "test"})

	assert.True(t, ch.DefinitionEnabled, "DefinitionEnabled defaults to true")
	assert.True(t, ch.ExternalEnabled, "ExternalEnabled defaults to true")
	assert.True(t, ch.IgnoreEnabled, "IgnoreEnabled defaults to true")
	assert.False(t, ch.Deactivate, "Deactivate defaults to false")
}
