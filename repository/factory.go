package repository

import (
	"fmt"
)

// Config contains the settings needed to create a database backend.
type Config struct {
	Engine   string `yaml:"engine"`
	Name     string `yaml:"name"`
	File     string `yaml:"file"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

// Engine names supported by New.
const (
	EngineSqlite = "sqlite"
)

// New builds the database backend selected by conf.
// For SQLite, use NewDatabase directly from repository/sqlite package.
// The returned database is not connected yet; call Init on it before use.
func New(conf Config) (ZbotDatabase, error) {
	switch conf.Engine {
	case "":
		return nil, ErrNoEngine
	case EngineSqlite:
		// Import the sqlite package's NewDatabase function
		// This is done via a separate init or the user calls sqlite.NewDatabase directly
		return nil, fmt.Errorf("use sqlite.NewDatabase directly for SQLite backend")
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedEngine, conf.Engine)
	}
}
