package repository

// ZbotDatabase is the full database interface composed of lifecycle methods
// and domain-specific repositories.
type ZbotDatabase interface {
	// Engine returns the backend name (e.g. "sqlite")
	Engine() string
	GetConnectionInfo() string
	Init() error
	Close()

	DefinitionRepository
	UserIgnoreRepository
	ChannelRepository
}
