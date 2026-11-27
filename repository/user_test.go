package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"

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
