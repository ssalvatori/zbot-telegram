package repository

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tele "gopkg.in/telebot.v4"
)

func TestNewUser(t *testing.T) {
	var newUser User

	sender := tele.User{
		FirstName: "stefano",
		Username:  "ssalvatori",
	}

	newUser = User{
		Username: "ssalvatori",
		Ident:    "stefano",
	}

	assert.Equal(t, newUser, NewUser(&sender), "creating with username")

	sender = tele.User{
		FirstName: "stefano",
		Username:  "",
	}
	newUser = User{
		Username: "stefano",
		Ident:    "stefano",
	}

	assert.Equal(t, newUser, NewUser(&sender), "creating without username")

}

func TestNormalizeUsername(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "lowercase", input: "Alice", want: "alice"},
		{name: "optional at", input: "@Alice", want: "alice"},
		{name: "surrounding whitespace", input: "  @Alice  ", want: "alice"},
		{name: "already normalized", input: "alice_123", want: "alice_123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, NormalizeUsername(tt.input))
		})
	}
}

func TestParseUsername(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "valid", input: "@Alice", want: "alice"},
		{name: "minimum length", input: "a_123", want: "a_123"},
		{name: "maximum length", input: strings.Repeat("a", 32), want: strings.Repeat("a", 32)},
		{name: "empty", input: "", wantErr: true},
		{name: "too short", input: "abcd", wantErr: true},
		{name: "too long", input: strings.Repeat("a", 33), wantErr: true},
		{name: "invalid character", input: "alice!", wantErr: true},
		{name: "double at", input: "@@alice", wantErr: true},
		{name: "inner whitespace", input: "alice smith", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseUsername(tt.input)
			if tt.wantErr {
				assert.ErrorIs(t, err, ErrInvalidUsername)
				assert.Empty(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
