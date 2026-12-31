package sqlite

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/ssalvatori/zbot-telegram/repository"
	"gorm.io/gorm"
)

// IgnoreListRepository implements repository.IgnoreListRepository for SQLite.
type IgnoreListRepository struct {
	db *gorm.DB
}

// NewIgnoreListRepository creates a SQLite ignore-list repository.
func NewIgnoreListRepository(db *gorm.DB) *IgnoreListRepository {
	return &IgnoreListRepository{db: db}
}

// IgnoreList returns active ignores for a channel, consolidated by username.
func (r *IgnoreListRepository) IgnoreList(channelID uint) ([]repository.IgnoreList, error) {
	ignoredUsers := []repository.IgnoreList{}
	now := r.db.NowFunc().Unix()
	if err := r.db.Model(&repository.IgnoreList{}).
		Where("channel_id = ?", channelID).
		Where("valid_until > ?", now).
		Find(&ignoredUsers).Error; err != nil {
		return nil, fmt.Errorf("ignore list query: %w", err)
	}
	return consolidateIgnoreLists(ignoredUsers), nil
}

func consolidateIgnoreLists(ignoredUsers []repository.IgnoreList) []repository.IgnoreList {
	byUsername := make(map[string]repository.IgnoreList, len(ignoredUsers))
	for _, ignore := range ignoredUsers {
		username := repository.NormalizeUsername(ignore.Username)
		if username == "" {
			continue
		}
		current, exists := byUsername[username]
		if !exists || ignore.ValidUntil > current.ValidUntil {
			ignore.Username = username
			byUsername[username] = ignore
		}
	}

	result := make([]repository.IgnoreList, 0, len(byUsername))
	for _, ignore := range byUsername {
		result = append(result, ignore)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].ValidUntil == result[j].ValidUntil {
			return result[i].Username < result[j].Username
		}
		return result[i].ValidUntil < result[j].ValidUntil
	})
	return result
}

// CheckIgnore reports whether a user has an active ignore in a channel.
func (r *IgnoreListRepository) CheckIgnore(username string, channelID uint) (bool, error) {
	normalized, err := repository.ParseUsername(username)
	if err != nil {
		return false, fmt.Errorf("check ignore username: %w", err)
	}

	var count int64
	now := r.db.NowFunc().Unix()
	if err := r.db.Model(&repository.IgnoreList{}).
		Where("username = ? COLLATE NOCASE", normalized).
		Where("channel_id = ?", channelID).
		Where("valid_until > ?", now).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("check ignore query: %w", err)
	}
	return count > 0, nil
}

// IgnoreListAdd creates an ignore or extends the latest active expiry.
// The boolean return value is true when an active ignore was extended.
func (r *IgnoreListRepository) IgnoreListAdd(
	ignore repository.IgnoreList,
	duration time.Duration,
) (repository.IgnoreList, bool, error) {
	username, err := repository.ParseUsername(ignore.Username)
	if err != nil {
		return repository.IgnoreList{}, false, fmt.Errorf("add ignore username: %w", err)
	}
	if duration <= 0 {
		return repository.IgnoreList{}, false, errors.New("ignore duration must be positive")
	}

	now := r.db.NowFunc()
	var result repository.IgnoreList
	var extended bool
	err = r.db.Transaction(func(tx *gorm.DB) error {
		var existing []repository.IgnoreList
		if err := tx.Where("channel_id = ? AND username = ? COLLATE NOCASE", ignore.ChannelID, username).
			Find(&existing).Error; err != nil {
			return fmt.Errorf("find existing ignore: %w", err)
		}

		validUntil := now.Add(duration).Unix()
		var latestActive int64
		for _, item := range existing {
			if item.ValidUntil > now.Unix() && item.ValidUntil > latestActive {
				latestActive = item.ValidUntil
			}
		}
		extended = latestActive > 0
		if extended {
			validUntil = time.Unix(latestActive, 0).Add(duration).Unix()
		}

		if err := tx.Where("channel_id = ? AND username = ? COLLATE NOCASE", ignore.ChannelID, username).
			Delete(&repository.IgnoreList{}).Error; err != nil {
			return fmt.Errorf("consolidate ignore rows: %w", err)
		}

		result = repository.IgnoreList{
			Username:   username,
			CreatedAt:  now.Unix(),
			ValidUntil: validUntil,
			CreatedBy:  ignore.CreatedBy,
			ChannelID:  ignore.ChannelID,
		}
		if err := tx.Create(&result).Error; err != nil {
			return fmt.Errorf("create ignore: %w", err)
		}
		return nil
	})
	if err != nil {
		return repository.IgnoreList{}, false, fmt.Errorf("add ignore: %w", err)
	}
	return result, extended, nil
}

// IgnoreListDelete removes all rows for an active username and channel ignore.
func (r *IgnoreListRepository) IgnoreListDelete(username string, channelID uint) error {
	normalized, err := repository.ParseUsername(username)
	if err != nil {
		return fmt.Errorf("delete ignore username: %w", err)
	}

	now := r.db.NowFunc().Unix()
	err = r.db.Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&repository.IgnoreList{}).
			Where("channel_id = ? AND username = ? COLLATE NOCASE", channelID, normalized).
			Where("valid_until > ?", now).
			Count(&count).Error; err != nil {
			return fmt.Errorf("find active ignore: %w", err)
		}
		if count == 0 {
			return repository.ErrIgnoreNotFound
		}
		if err := tx.Where("channel_id = ? AND username = ? COLLATE NOCASE", channelID, normalized).
			Delete(&repository.IgnoreList{}).Error; err != nil {
			return fmt.Errorf("delete ignore rows: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("delete ignore: %w", err)
	}
	return nil
}

// IgnoreListClear removes every ignore row for a channel.
func (r *IgnoreListRepository) IgnoreListClear(channelID uint) error {
	if err := r.db.Where("channel_id = ?", channelID).Delete(&repository.IgnoreList{}).Error; err != nil {
		return fmt.Errorf("clear ignore list: %w", err)
	}
	return nil
}

// CleanupIgnoreList removes expired entries from the ignore list.
func (r *IgnoreListRepository) CleanupIgnoreList() error {
	now := r.db.NowFunc().Unix()
	if err := r.db.Where("valid_until <= ?", now).Delete(&repository.IgnoreList{}).Error; err != nil {
		return fmt.Errorf("ignore cleanup: %w", err)
	}
	return nil
}
