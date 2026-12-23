package command_definition

import "github.com/ssalvatori/zbot-telegram/repository"

// userTest is shared by every learn command test and must not be mutated.
var userTest = repository.User{
	Username: "ssalvatori",
	Ident:    "stefano",
	Host:     "localhost",
}
