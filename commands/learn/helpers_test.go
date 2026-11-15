package command_learn

import "github.com/ssalvatori/zbot-telegram/user"

// userTest is shared by every learn command test and must not be mutated.
var userTest = user.User{
	Username: "ssalvatori",
	Ident:    "stefano",
	Host:     "localhost",
	Level:    100,
}
