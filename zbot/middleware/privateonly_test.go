package middleware

import (
	"testing"

	"github.com/stretchr/testify/assert"
	tele "gopkg.in/telebot.v4"
)

func TestPrivateOnly(t *testing.T) {
	tests := []struct {
		name       string
		message    *tele.Message
		wantCalled bool
	}{
		{
			name: "private message passes",
			message: &tele.Message{
				Text:   "/logs",
				Sender: &tele.User{ID: 1},
				Chat:   &tele.Chat{ID: 1, Type: "private"},
			},
			wantCalled: true,
		},
		{
			name: "group message blocked",
			message: &tele.Message{
				Text:   "/logs",
				Sender: &tele.User{ID: 1},
				Chat:   &tele.Chat{ID: -100, Type: "group", Title: "Group"},
			},
			wantCalled: false,
		},
		{
			name: "supergroup message blocked",
			message: &tele.Message{
				Text:   "/logs",
				Sender: &tele.User{ID: 1},
				Chat:   &tele.Chat{ID: -200, Type: "supergroup", Title: "Supergroup"},
			},
			wantCalled: false,
		},
		{
			name:       "nil message blocked",
			message:    nil,
			wantCalled: false,
		},
		{
			name: "nil chat blocked",
			message: &tele.Message{
				Text:   "/logs",
				Sender: &tele.User{ID: 1},
				Chat:   nil,
			},
			wantCalled: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			next := func(c tele.Context) error {
				called = true
				return nil
			}

			ctx := (&tele.Bot{}).NewContext(tele.Update{Message: tt.message})

			err := PrivateOnly()(next)(ctx)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantCalled, called)
		})
	}
}
