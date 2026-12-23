package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/ssalvatori/zbot-telegram/repository"
	"gorm.io/gorm"
)

// DefinitionRepository implements repository.DefinitionRepository for SQLite
type DefinitionRepository struct {
	db *gorm.DB
}

// NewDefinitionRepository creates a new SQLite definition repository
func NewDefinitionRepository(db *gorm.DB) *DefinitionRepository {
	return &DefinitionRepository{db: db}
}

// Statistics get total number of definitions
func (r *DefinitionRepository) Statistics(channelID uint) (string, error) {
	var count int64
	if result := r.db.Model(&repository.Definition{}).Where("channel_id = ?", channelID).Count(&count); result.Error != nil {
		return "", fmt.Errorf("statistics query: %w", result.Error)
	}
	return strconv.FormatInt(count, 10), nil
}

// Last get last X definitions
func (r *DefinitionRepository) Last(channelID uint, limit int) ([]repository.Definition, error) {
	definitions := []repository.Definition{}
	if err := r.db.Model(&repository.Definition{}).Where("channel_id = ?", channelID).Limit(limit).Order("ID desc").Find(&definitions).Error; err != nil {
		return nil, fmt.Errorf("last query: %w", err)
	}
	return definitions, nil
}

// Top get definition with the most numbers of hits
func (r *DefinitionRepository) Top(channelID uint, limit int) ([]repository.Definition, error) {
	definitions := []repository.Definition{}
	if err := r.db.Model(&repository.Definition{}).Where("channel_id = ?", channelID).Limit(limit).Order("hits desc").Find(&definitions).Error; err != nil {
		return []repository.Definition{}, fmt.Errorf("top query: %w", err)
	}
	if len(definitions) == 0 {
		return []repository.Definition{}, repository.ErrNotFound
	}
	return definitions, nil
}

// Rand get a random definition from the DB
func (r *DefinitionRepository) Rand(channelID uint, limit int) ([]repository.Definition, error) {
	definitions := []repository.Definition{}
	if err := r.db.Model(&repository.Definition{}).Where("channel_id = ?", channelID).Limit(limit).Order("random()").Find(&definitions).Error; err != nil {
		return []repository.Definition{}, fmt.Errorf("rand query: %w", err)
	}
	if len(definitions) == 0 {
		return []repository.Definition{}, repository.ErrNotFound
	}
	return definitions, nil
}

// Get get a definition from the db using term
func (r *DefinitionRepository) Get(term string, channelID uint) (repository.Definition, error) {
	var def repository.Definition
	if result := r.db.Model(&repository.Definition{}).Where("term = ? COLLATE NOCASE", term).Where("channel_id = ?", channelID).First(&def); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return repository.Definition{}, repository.ErrNotFound
		}
		return repository.Definition{}, fmt.Errorf("get %q: %w", term, result.Error)
	}
	return def, nil
}

// IncreaseHits increase the definition hits by one
func (r *DefinitionRepository) IncreaseHits(id uint) error {
	if err := r.db.Model(&repository.Definition{}).Where("id = ?", id).UpdateColumn("hits", gorm.Expr("hits + ?", 1)).Error; err != nil {
		return fmt.Errorf("increase hits %d: %w", id, err)
	}
	return nil
}

var likeReplacer = strings.NewReplacer(
	`\`, `\\`,
	`%`, `\%`,
	`_`, `\_`,
)

func escapeLike(s string) string {
	return likeReplacer.Replace(s)
}

// Find terms with criteria inside of the meaning
func (r *DefinitionRepository) Find(criteria string, channelID uint, limit int) ([]repository.Definition, error) {
	definitions := []repository.Definition{}
	pattern := "%" + escapeLike(criteria) + "%"

	result := r.db.Model(&repository.Definition{}).Where(`meaning COLLATE NOCASE LIKE ? ESCAPE '\'`, pattern).Where("channel_id = ?", channelID).Limit(limit).Order("random()").Find(&definitions)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return []repository.Definition{}, repository.ErrNotFound
		}
		return []repository.Definition{}, result.Error
	}
	if result.RowsAffected == 0 {
		return []repository.Definition{}, repository.ErrNotFound
	}
	return definitions, nil
}

// Search find list of term with a given pattern
func (r *DefinitionRepository) Search(criteria string, channelID uint, limit int) ([]repository.Definition, error) {
	definitions := []repository.Definition{}
	pattern := "%" + escapeLike(criteria) + "%"

	result := r.db.Model(&repository.Definition{}).Where(`term COLLATE NOCASE LIKE ? ESCAPE '\'`, pattern).Where("channel_id = ?", channelID).Limit(limit).Order("random()").Find(&definitions)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return []repository.Definition{}, repository.ErrNotFound
		}
		return []repository.Definition{}, result.Error
	}
	if result.RowsAffected == 0 {
		return []repository.Definition{}, repository.ErrNotFound
	}
	return definitions, nil
}

const maxSetAttempts = 100

// Set create a new term in the db.
func (r *DefinitionRepository) Set(definition repository.Definition) (string, error) {
	slog.Debug("set definition", "definition", definition)
	for attempt := 0; attempt < maxSetAttempts; attempt++ {
		term := definition.Term
		if attempt > 0 {
			term = fmt.Sprintf("%s%d", definition.Term, attempt)
		}

		forgotten, err := r.forgottenTermExists(term, definition.ChannelID)
		if err != nil {
			return "", fmt.Errorf("check forgotten definition %q: %w", term, err)
		}
		if forgotten {
			slog.Debug("forgotten term, trying next suffix", "term", term)
			continue
		}

		err = r._set(term, definition)
		if err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				slog.Debug("term already exists, trying next suffix", "term", term)
				continue
			}
			return "", fmt.Errorf("create definition %q: %w", term, err)
		}
		return term, nil
	}
	return "", fmt.Errorf("%w: %q after %d attempts", repository.ErrTermCollisionLimit, definition.Term, maxSetAttempts)
}

// forgottenTermExists reports whether a soft-deleted term exists in the channel.
func (r *DefinitionRepository) forgottenTermExists(term string, channelID uint) (bool, error) {
	var count int64
	err := r.db.Unscoped().Model(&repository.Definition{}).
		Where("term = ? COLLATE NOCASE", term).
		Where("channel_id = ?", channelID).
		Where("deleted_at IS NOT NULL").
		Count(&count).Error
	return count > 0, err
}

// _set create a new definition
func (r *DefinitionRepository) _set(term string, definition repository.Definition) error {
	definition.Term = term
	if err := r.db.Model(&repository.Definition{}).Create(&definition).Error; err != nil {
		return err
	}
	return nil
}

// Append append meaning to a given definition
func (r *DefinitionRepository) Append(item repository.Definition) error {
	definition, err := r.Get(item.Term, item.ChannelID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return fmt.Errorf("append %q: %w", item.Term, repository.ErrNotFound)
		}
		return repository.ErrInternalError
	}

	if !definition.Locked.Bool {
		appenedMeaning := fmt.Sprintf("%s. %s", definition.Meaning, item.Meaning)
		def := repository.Definition{Meaning: appenedMeaning, Author: item.Author}
		if err := r.db.Model(&definition).Updates(def).Error; err != nil {
			return fmt.Errorf("append definition %q: %w", item.Term, err)
		}
		return nil
	}
	return repository.ErrLocked
}

// Lock a given definition (no more append or forget)
func (r *DefinitionRepository) Lock(item repository.Definition) error {
	definition, err := r.Get(item.Term, item.ChannelID)
	if err != nil {
		return fmt.Errorf("lock get %q: %w", item.Term, err)
	}

	if !definition.Locked.Bool {
		def := repository.Definition{
			Locked:   sql.NullBool{Bool: true, Valid: true},
			LockedBy: sql.NullString{String: item.Author, Valid: true},
		}
		if err := r.db.Model(&definition).Updates(def).Error; err != nil {
			return fmt.Errorf("lock update %q: %w", item.Term, err)
		}
		return nil
	}
	return fmt.Errorf("%w: already locked by %q", repository.ErrLocked, definition.LockedBy.String)
}

// Forget soft-deletes a definition if it exists and is not locked.
func (r *DefinitionRepository) Forget(item repository.Definition) error {
	definition, err := r.Get(item.Term, item.ChannelID)
	if err != nil {
		return err
	}

	if definition.Locked.Bool {
		return repository.ErrLocked
	}

	return r.db.Transaction(func(tx *gorm.DB) error {
		if item.DeletedBy.Valid {
			if err := tx.Model(&definition).Update("deleted_by", item.DeletedBy).Error; err != nil {
				return fmt.Errorf("forget update deleted_by %q: %w", item.Term, err)
			}
		}
		if err := tx.Delete(&definition).Error; err != nil {
			return fmt.Errorf("forget delete %q: %w", item.Term, err)
		}
		return nil
	})
}
