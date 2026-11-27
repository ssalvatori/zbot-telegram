package middleware

import (
	"testing"

	"github.com/stretchr/testify/assert"
	tele "gopkg.in/telebot.v4"
)

func TestRegistryChannel(t *testing.T) {
	tests := []struct {
		name      string
		message   *tele.Message
		wantTrack bool
	}{
		{
			name: "group message with text is tracked",
			message: &tele.Message{
				Text: "hello",
				Chat: &tele.Chat{ID: 1, Type: "group", Title: "Test Group"},
			},
			wantTrack: true,
		},
		{
			name: "supergroup message with text is tracked",
			message: &tele.Message{
				Text: "hello",
				Chat: &tele.Chat{ID: 2, Type: "supergroup", Title: "Test Supergroup"},
			},
			wantTrack: true,
		},
		{
			name: "private message is not tracked",
			message: &tele.Message{
				Text: "hello",
				Chat: &tele.Chat{ID: 3, Type: "private"},
			},
			wantTrack: false,
		},
		{
			name: "empty text is not tracked",
			message: &tele.Message{
				Text: "",
				Chat: &tele.Chat{ID: 4, Type: "group"},
			},
			wantTrack: false,
		},
		{
			name:      "nil message is not tracked",
			message:   nil,
			wantTrack: false,
		},
		{
			name: "nil chat is not tracked",
			message: &tele.Message{
				Text: "hello",
				Chat: nil,
			},
			wantTrack: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var trackedChat tele.Chat
			trackCalled := false
			trackFunc := func(chat tele.Chat) {
				trackCalled = true
				trackedChat = chat
			}

			nextCalled := false
			next := func(c tele.Context) error {
				nextCalled = true
				return nil
			}

			ctx := (&tele.Bot{}).NewContext(tele.Update{Message: tt.message})

			err := RegistryChannel(trackFunc)(next)(ctx)
			assert.NoError(t, err)
			assert.True(t, nextCalled, "next handler should always be called")
			assert.Equal(t, tt.wantTrack, trackCalled)

			if tt.wantTrack {
				assert.Equal(t, tt.message.Chat.ID, trackedChat.ID)
				assert.Equal(t, tt.message.Chat.Title, trackedChat.Title)
			}
		})
	}
}
