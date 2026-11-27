package repository

import (
	"database/sql"

	"gorm.io/gorm"
)

// Definition struct
type Definition struct {
	ID        uint   `gorm:"primaryKey"`
	Term      string `gorm:"uniqueIndex:idx_term_channel,where:deleted_at IS NULL"`
	Meaning   string
	Author    string
	ChannelID uint `gorm:"uniqueIndex:idx_term_channel,where:deleted_at IS NULL"`
	Hits      uint
	Link      sql.NullInt32

	CreatedAt int64 `gorm:"autoCreateTime"`
	UpdatedAt int64 `gorm:"autoCreateTime;autoUpdateTime"`
	DeletedAt gorm.DeletedAt
	Locked    sql.NullBool `gorm:"default:false"`
	LockedBy  sql.NullString
	DeletedBy sql.NullString
}

// DefinitionRepository defines persistence operations for learned definitions,
// scoped by Channel.ID.
type DefinitionRepository interface {
	Statistics(channelID uint) (string, error)
	Last(channelID uint, limit int) ([]Definition, error)
	Append(Definition) error
	Top(channelID uint, limit int) ([]Definition, error)
	Rand(channelID uint, limit int) ([]Definition, error)
	Get(term string, channelID uint) (Definition, error)
	Set(Definition) (string, error)
	Find(criteria string, channelID uint, limit int) ([]Definition, error)
	Search(criteria string, channelID uint, limit int) ([]Definition, error)
	Forget(Definition) error
	Lock(Definition) error
	IncreaseHits(uint) error
}
