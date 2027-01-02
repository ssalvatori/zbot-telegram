package zbot

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tele "gopkg.in/telebot.v4"
)

// decodeSendMessage decodes a telebot sendMessage JSON body into a sentMessage.
// chat_id is decoded as any because Telegram may send it as string or number;
// decode errors fail the test loudly instead of yielding empty fields.
func decodeSendMessage(t *testing.T, r *http.Request) sentMessage {
	t.Helper()
	var payload struct {
		ChatID any    `json:"chat_id"`
		Text   string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		t.Errorf("decode sendMessage body: %v", err)
	}
	return sentMessage{ChatID: fmt.Sprint(payload.ChatID), Text: payload.Text}
}

// fakeTelegramTransport answers telebot API calls without network: getUpdates
// returns an empty list, getChat returns the admin user, sendMessage calls are
// recorded on sent, and every other method gets a generic ok:true.
func fakeTelegramTransport(t *testing.T, sent chan<- sentMessage) *http.Client {
	t.Helper()
	return &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		var result string
		switch {
		case strings.Contains(r.URL.Path, "getUpdates"):
			result = `[]`
		case strings.Contains(r.URL.Path, "getChat"):
			result = `{"id":123,"first_name":"Admin","username":"admin","type":"private"}`
		case strings.Contains(r.URL.Path, "sendMessage"):
			if sent != nil {
				sent <- decodeSendMessage(t, r)
			}
			result = `{"message_id":1,"date":1,"chat":{"id":1,"type":"private"}}`
		default:
			result = `true`
		}
		header := make(http.Header)
		header.Set("Content-Type", "application/json")
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"ok":true,"result":` + result + `}`)),
			Header:     header,
		}, nil
	})}
}

func newFakeTeleBot(t *testing.T, sent chan<- sentMessage) *tele.Bot {
	t.Helper()
	tb, err := tele.NewBot(tele.Settings{Token: "1:abc", Offline: true, Client: fakeTelegramTransport(t, sent)})
	require.NoError(t, err)
	return tb
}

func assertNoSend(t *testing.T, sent <-chan sentMessage) {
	t.Helper()
	select {
	case m := <-sent:
		t.Fatalf("unexpected send: %+v", m)
	case <-time.After(150 * time.Millisecond):
	}
}

func waitSend(t *testing.T, sent <-chan sentMessage) sentMessage {
	t.Helper()
	select {
	case m := <-sent:
		return m
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for sendMessage")
		return sentMessage{}
	}
}

func TestLogSecrets(t *testing.T) {
	// Formatted connection strings also expose their raw value.
	assert.Equal(t, []string{"tok", "DB: /x.db", "/x.db"}, logSecrets("tok", "DB: /x.db"))
	// Values without the "DB: " prefix are not duplicated.
	assert.Equal(t, []string{"tok", "mock"}, logSecrets("tok", "mock"))
}

func TestLoadConfig(t *testing.T) {
	conf := &Configuration{
		Zbot: ConfigurationZbot{Token: "tok", IgnoreDuration: 42, Ignore: true, Admins: []int64{1, 2}},
		Modules: ConfigurationModules{
			Path: "/m",
			List: []ConfigurationModule{{Key: "k", File: "f", Description: "d"}},
		},
	}
	cfg, err := LoadConfig(conf)
	require.NoError(t, err)
	assert.Equal(t, "tok", cfg.Token)
	assert.Equal(t, 42, cfg.IgnoreDuration)
	assert.True(t, cfg.Flags.Ignore)
	assert.Equal(t, []int64{1, 2}, cfg.Admins)
	assert.Equal(t, "/m", cfg.ModulesPath)
	require.Len(t, cfg.Modules, 1)
	assert.Equal(t, "k", cfg.Modules[0].Key)
}

func TestTrackChannel(t *testing.T) {
	b := newTestBot(&repository.ZbotDatabaseMock{})
	b.trackChannel(tele.Chat{ID: 5, Title: "t"}) // must not panic
}

func TestSetupAdministratorsAndCleanUp(t *testing.T) {
	sent := make(chan sentMessage, 10)
	tb := newFakeTeleBot(t, sent)

	b := newTestBotWithConfig(&repository.ZbotDatabaseMock{}, Config{Admins: []int64{123}})

	admins := b.setupAdministrators(tb)
	require.Len(t, admins, 1)
	assert.Equal(t, int64(123), admins[0].ID)
	assert.Equal(t, "admin", admins[0].Username)
	// the "I'm online" notification was sent to the admin
	assert.Equal(t, "123", waitSend(t, sent).ChatID)

	b.cleanUpCommands(tb) // DeleteCommands via fake transport; must not panic
}

func TestHandleText(t *testing.T) {
	sent := make(chan sentMessage, 10)
	tb := newFakeTeleBot(t, sent)

	b := newTestBot(&repository.ZbotDatabaseMock{})
	tb.Handle(tele.OnText, b.handleText)

	user := &tele.User{ID: 7, Username: "tester"}
	chat := &tele.Chat{ID: -100, Type: "group", Title: "g"}

	// non-command text: no response
	tb.ProcessUpdate(textUpdate("hello there", user, chat))
	assertNoSend(t, sent)

	// command text: the bot answers
	tb.ProcessUpdate(textUpdate("!ping", user, chat))
	assert.Equal(t, "pong!!", waitSend(t, sent).Text)
}

func TestHandleAdminText(t *testing.T) {
	tb := newFakeTeleBot(t, nil)
	b := newTestBot(&repository.ZbotDatabaseMock{})

	ctx := tb.NewContext(textUpdate("/logs", &tele.User{ID: 123, Username: "admin"}, &tele.Chat{ID: 123, Type: "private"}))
	assert.NoError(t, b.handleAdminText(ctx))

	// nil sender: no-op, no panic
	ctx2 := tb.NewContext(tele.Update{Message: &tele.Message{}})
	assert.NoError(t, b.handleAdminText(ctx2))
}

func TestRegisterExternalModulesAndHandle(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "mymod"), []byte("#!/bin/sh\necho module-output\n"), 0o755))

	sent := make(chan sentMessage, 10)
	tb := newFakeTeleBot(t, sent)

	b := newTestBotWithConfig(&repository.ZbotDatabaseMock{}, Config{
		ModulesPath: dir + "/",
		Modules:     []ExternalModule{{Key: "mymod", File: "mymod", Description: "test module"}},
	})
	b.registerExternalModules(tb)

	tb.ProcessUpdate(textUpdate("/mymod hello", &tele.User{ID: 7, Username: "tester"}, &tele.Chat{ID: -100, Type: "group", Title: "g"}))
	assert.Contains(t, waitSend(t, sent).Text, "module-output")
}

func TestRunOffline(t *testing.T) {
	sent := make(chan sentMessage, 100)
	client := fakeTelegramTransport(t, sent)

	old := teleNewBot
	teleNewBot = func(pref tele.Settings) (*tele.Bot, error) {
		pref.Offline = true
		pref.Client = client
		return tele.NewBot(pref)
	}
	defer func() { teleNewBot = old }()

	b := newTestBotWithConfig(&repository.ZbotDatabaseMock{}, Config{Admins: []int64{123}, Token: "1:abc"})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- b.Run(ctx) }()

	// Deterministic sync: wait until the "I'm online" admin notification has
	// actually been sent (proves Run booted through setupAdministrators),
	// then shut down.
	msg := waitSend(t, sent)
	assert.Contains(t, msg.Text, "I'm online")
	cancel()

	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after context cancellation")
	}
}
