package repository

import "time"

// IgnoreList represents a user that is temporarily ignored.
type IgnoreList struct {
	Username   string `gorm:"index:idx_ignore_list_channel_username"`
	CreatedAt  int64  `gorm:"autoCreateTime"`
	ValidUntil int64
	CreatedBy  string
	ChannelID  uint `gorm:"index:idx_ignore_list_channel_username"`
}

// TableName preserves the existing user_ignores table after the model rename.
func (IgnoreList) TableName() string {
	return "user_ignores"
}

// IgnoreListRepository defines persistence operations for ignored users.
type IgnoreListRepository interface {
	IgnoreList(channelID uint) ([]IgnoreList, error)
	CheckIgnore(username string, channelID uint) (bool, error)
	IgnoreListAdd(ignore IgnoreList, duration time.Duration) (IgnoreList, error)
	IgnoreListDelete(username string, channelID uint) error
	IgnoreListClear(channelID uint) error
	CleanupIgnoreList() error
}
