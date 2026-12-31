package repository

import (
	"errors"
	"time"

	"gopkg.in/telebot.v4"
)

// ZbotDatabaseMock mock object
type ZbotDatabaseMock struct {
	File              string
	Term              string
	Meaning           string
	Author            string
	CreateAt          int64
	UpdateAt          int64
	FindTerms         []string
	SearchTerms       []string
	NotFound          bool
	RandDef           []Definition
	User              telebot.User
	IgnoredUsernames  []string
	IgnoreUser        bool
	Error             bool
	IgnoreListCleaned bool
	Channel           Channel
	// ChannelExists, when non-nil, overrides the default CheckIfChannelExist result.
	ChannelExists *bool
	// Call markers set when the corresponding channel method is invoked.
	AddedChannel    bool
	EnabledChannel  bool
	DisabledChannel bool
	UserIgnored     []IgnoreList
	// Now overrides the mock clock when set.
	Now time.Time
	// Ignore call captures used by command and message-processing tests.
	IgnoreDuration       time.Duration
	AddedIgnore          IgnoreList
	DeletedIgnoreName    string
	DeletedIgnoreChannel uint
	ClearedIgnoreChannel uint
	CheckedIgnoreName    string
	CheckedIgnoreChannel uint
	// Statistics returns this value
	StatisticsValue string
}

func (d *ZbotDatabaseMock) currentTime() time.Time {
	if !d.Now.IsZero() {
		return d.Now
	}
	return time.Now()
}

// Engine mock
func (d *ZbotDatabaseMock) Engine() string {
	return "mock"
}

// GetConnectionInfo mock
func (d *ZbotDatabaseMock) GetConnectionInfo() string {
	return "mock"
}

// Init mock
func (d *ZbotDatabaseMock) Init() error {
	return nil
}

// Close mock
func (d *ZbotDatabaseMock) Close() {
}

// Statistics mock
func (d *ZbotDatabaseMock) Statistics(channelID uint) (string, error) {
	if d.Error {
		return "", errors.New("mock")
	}
	if d.StatisticsValue != "" {
		return d.StatisticsValue, nil
	}
	return "0", nil
}

// Top mock
func (d *ZbotDatabaseMock) Top(channelID uint, limit int) ([]Definition, error) {
	var items []Definition

	if d.Error {
		return nil, errors.New("mock")
	}

	for _, value := range d.FindTerms {
		items = append(items, Definition{Term: value})
	}

	return items, nil
}

// Rand mock
func (d *ZbotDatabaseMock) Rand(channelID uint, limit int) ([]Definition, error) {
	if d.Error {
		return []Definition{}, errors.New("mock")
	}
	return d.RandDef, nil
}

// Last mock
func (d *ZbotDatabaseMock) Last(channelID uint, last int) ([]Definition, error) {

	if d.Error {
		return []Definition{}, errors.New("mock")
	}

	return []Definition{{Term: d.Term, Meaning: d.Meaning}}, nil
}

// Set mock
func (d *ZbotDatabaseMock) Set(def Definition) (string, error) {
	if d.Error {
		return "", errors.New("mock")
	}
	return def.Term, nil
}

// Find mock
func (d *ZbotDatabaseMock) Find(criteria string, channelID uint, limit int) ([]Definition, error) {
	if d.NotFound {
		return []Definition{}, nil
	}
	if d.Error {
		return nil, errors.New("mock")
	}
	return []Definition{{Term: d.Term}}, nil
}

// Get definition mock
func (d *ZbotDatabaseMock) Get(term string, channelID uint) (Definition, error) {
	if d.NotFound {
		return Definition{}, ErrNotFound
	}
	if d.Error {
		return Definition{}, errors.New("mock")
	}
	return Definition{Term: d.Term, Meaning: d.Meaning, Author: d.Author, UpdatedAt: d.UpdateAt}, nil
}

// _set mock
func (d *ZbotDatabaseMock) _set(term string, def Definition) error {

	if d.Error {
		return errors.New("mock")
	}

	return nil
}

// Search mock
func (d *ZbotDatabaseMock) Search(str string, channelID uint, limit int) ([]Definition, error) {
	var items []Definition

	if d.Error {
		return []Definition{}, errors.New("mock")
	}

	for _, value := range d.SearchTerms {
		items = append(items, Definition{Term: value})
	}

	return items, nil
}

// CheckIgnore mock reports an active ignore for a username and channel.
func (d *ZbotDatabaseMock) CheckIgnore(username string, channelID uint) (bool, error) {
	normalized, err := ParseUsername(username)
	if err != nil {
		return false, err
	}
	d.CheckedIgnoreName = normalized
	d.CheckedIgnoreChannel = channelID
	if d.Error {
		return false, errors.New("mock")
	}
	if d.IgnoreUser {
		return true, nil
	}

	now := d.currentTime().Unix()
	for _, ignore := range d.UserIgnored {
		if ignore.ChannelID == channelID && NormalizeUsername(ignore.Username) == normalized && ignore.ValidUntil > now {
			return true, nil
		}
	}
	return false, nil
}

func (d *ZbotDatabaseMock) partitionIgnoreLists(username string, channelID uint) ([]IgnoreList, []IgnoreList) {
	matches := []IgnoreList{}
	remaining := make([]IgnoreList, 0, len(d.UserIgnored))
	for _, ignore := range d.UserIgnored {
		if ignore.ChannelID == channelID && NormalizeUsername(ignore.Username) == username {
			matches = append(matches, ignore)
			continue
		}
		remaining = append(remaining, ignore)
	}
	return matches, remaining
}

// IgnoreListAdd mock creates or extends an ignore using the mock clock.
func (d *ZbotDatabaseMock) IgnoreListAdd(ignore IgnoreList, duration time.Duration) (IgnoreList, bool, error) {
	if d.Error {
		return IgnoreList{}, false, errors.New("mock")
	}
	normalized, err := ParseUsername(ignore.Username)
	if err != nil {
		return IgnoreList{}, false, err
	}
	if duration <= 0 {
		return IgnoreList{}, false, errors.New("ignore duration must be positive")
	}

	now := d.currentTime()
	matches, remaining := d.partitionIgnoreLists(normalized, ignore.ChannelID)
	validUntil := now.Add(duration).Unix()
	var latestActive int64
	for _, item := range matches {
		if item.ValidUntil > now.Unix() && item.ValidUntil > latestActive {
			latestActive = item.ValidUntil
		}
	}
	extended := latestActive > 0
	if extended {
		validUntil = time.Unix(latestActive, 0).Add(duration).Unix()
	}

	result := IgnoreList{
		Username:   normalized,
		CreatedAt:  now.Unix(),
		ValidUntil: validUntil,
		CreatedBy:  ignore.CreatedBy,
		ChannelID:  ignore.ChannelID,
	}
	d.UserIgnored = append(remaining, result)
	d.AddedIgnore = result
	d.IgnoreDuration = duration
	return result, extended, nil
}

// IgnoreListDelete mock removes an active ignore for a username and channel.
func (d *ZbotDatabaseMock) IgnoreListDelete(username string, channelID uint) error {
	normalized, err := ParseUsername(username)
	if err != nil {
		return err
	}
	d.DeletedIgnoreName = normalized
	d.DeletedIgnoreChannel = channelID
	if d.Error {
		return errors.New("mock")
	}

	matches, remaining := d.partitionIgnoreLists(normalized, channelID)
	now := d.currentTime().Unix()
	active := false
	for _, ignore := range matches {
		if ignore.ValidUntil > now {
			active = true
			break
		}
	}
	if !active {
		return ErrIgnoreNotFound
	}
	d.UserIgnored = remaining
	return nil
}

// IgnoreListClear mock removes every ignore for a channel.
func (d *ZbotDatabaseMock) IgnoreListClear(channelID uint) error {
	d.ClearedIgnoreChannel = channelID
	if d.Error {
		return errors.New("mock")
	}
	kept := make([]IgnoreList, 0, len(d.UserIgnored))
	for _, ignore := range d.UserIgnored {
		if ignore.ChannelID != channelID {
			kept = append(kept, ignore)
		}
	}
	d.UserIgnored = kept
	return nil
}

// CleanupIgnoreList mock removes expired entries.
func (d *ZbotDatabaseMock) CleanupIgnoreList() error {
	d.IgnoreListCleaned = true
	if d.Error {
		return errors.New("mock")
	}
	now := d.currentTime().Unix()
	kept := make([]IgnoreList, 0, len(d.UserIgnored))
	for _, ignore := range d.UserIgnored {
		if ignore.ValidUntil > now {
			kept = append(kept, ignore)
		}
	}
	d.UserIgnored = kept
	return nil
}

// Lock mock
func (d *ZbotDatabaseMock) Lock(item Definition) error {
	if d.Error {
		return errors.New("mock")
	}
	return nil
}

// Append mock
func (d *ZbotDatabaseMock) Append(item Definition) error {
	if d.Error {
		return errors.New("mock")
	}
	return nil
}

// Forget mock
func (d *ZbotDatabaseMock) Forget(item Definition) error {
	if d.Error {
		return errors.New("mock")
	}
	return nil
}

// IncreaseHits mock
func (d *ZbotDatabaseMock) IncreaseHits(limit uint) error {
	return nil
}

func (d *ZbotDatabaseMock) AddChannel(telegramID int64, name string) error {
	if d.Error {
		return errors.New("mock")
	}
	d.AddedChannel = true
	return nil
}

func (d *ZbotDatabaseMock) RemoveChannel(telegramID int64) (bool, error) {
	if d.Error {
		return false, errors.New("mock")
	}
	return true, nil
}

func (d *ZbotDatabaseMock) DisableChannel(telegramID int64) (bool, error) {
	if d.Error {
		return false, errors.New("mock")
	}
	d.DisabledChannel = true
	return true, nil
}

func (d *ZbotDatabaseMock) EnableChannel(telegramID int64) (bool, error) {
	if d.Error {
		return false, errors.New("mock")
	}
	d.EnabledChannel = true
	return true, nil
}

func (d *ZbotDatabaseMock) ListChannels(onlyEnabled bool) ([]Channel, error) {
	if d.Error {
		return nil, errors.New("mock")
	}
	return []Channel{}, nil
}

func defaultMockChannel(telegramID int64) Channel {
	return Channel{ID: 1, TelegramID: telegramID, Name: "mock", DefinitionEnabled: true, ExternalEnabled: true, IgnoreEnabled: true}
}

// GetChannel returns d.Channel, defaulting to a channel with ID 1 when unset.
func (d *ZbotDatabaseMock) GetChannel(telegramID int64) (Channel, error) {
	if d.Error {
		return Channel{}, errors.New("mock")
	}
	if d.Channel.ID == 0 {
		return defaultMockChannel(telegramID), nil
	}
	return d.Channel, nil
}

// SetIgnoreEnabled mock updates the flag and clears entries when disabling.
func (d *ZbotDatabaseMock) SetIgnoreEnabled(telegramID int64, enabled bool) (bool, error) {
	if d.Error {
		return false, errors.New("mock")
	}
	if d.Channel.ID == 0 {
		d.Channel = defaultMockChannel(telegramID)
	}
	d.Channel.IgnoreEnabled = enabled
	if !enabled {
		kept := make([]IgnoreList, 0, len(d.UserIgnored))
		for _, ignore := range d.UserIgnored {
			if ignore.ChannelID != d.Channel.ID {
				kept = append(kept, ignore)
			}
		}
		d.UserIgnored = kept
	}
	return true, nil
}

func (d *ZbotDatabaseMock) CheckIfChannelExist(channelID int64) bool {
	if d.Error {
		return false
	}
	if d.ChannelExists != nil {
		return *d.ChannelExists
	}
	return true
}

// TrackChannel mock
func (d *ZbotDatabaseMock) TrackChannel(telegramID int64, name string) error {
	if d.Error {
		return errors.New("mock")
	}
	return nil
}

// IgnoreList mock returns active ignores for a channel.
func (d *ZbotDatabaseMock) IgnoreList(channelID uint) ([]IgnoreList, error) {
	if d.Error {
		return nil, errors.New("mock")
	}
	now := d.currentTime().Unix()
	items := []IgnoreList{}
	for _, ignore := range d.UserIgnored {
		if ignore.ChannelID == channelID && ignore.ValidUntil > now {
			items = append(items, ignore)
		}
	}
	return items, nil
}
