package zbot

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
	tele "gopkg.in/telebot.v4"
)

func TestIsAdmin(t *testing.T) {
	b := &Bot{
		cfg: Config{
			Admins: []int64{123},
		},
	}

	tests := []struct {
		name   string
		userID int64
		want   bool
	}{
		{"admin user", 123, true},
		{"other user", 456, false},
		{"zero ID", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, b.IsAdmin(tt.userID), "IsAdmin(%d)", tt.userID)
		})
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// sentMessage captures the payload of one outgoing Telegram sendMessage call.
type sentMessage struct {
	ChatID string
	Text   string
}

// newOfflineBot returns a telebot instance that never touches the network:
// every API call gets a canned 200 JSON response. sendMessage calls are
// decoded (telebot posts them as application/json) and reported on sent; when
// failSends is set the send fails and an event is pushed to failed instead.
func newOfflineBot(t *testing.T, sent chan<- sentMessage, failed chan<- struct{}, failSends bool) *tele.Bot {
	t.Helper()
	client := &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if strings.Contains(r.URL.Path, "sendMessage") {
			if failSends {
				if failed != nil {
					failed <- struct{}{}
				}
				return nil, errors.New("network down")
			}
			sent <- decodeSendMessage(t, r)
		}
		header := make(http.Header)
		header.Set("Content-Type", "application/json")
		return &http.Response{
			StatusCode: http.StatusOK,
			Body: io.NopCloser(strings.NewReader(
				`{"ok":true,"result":{"message_id":1,"date":1,"chat":{"id":1,"type":"private"}}}`)),
			Header: header,
		}, nil
	})}
	tb, err := tele.NewBot(tele.Settings{Token: "123456:ABCdefTestToken", Offline: true, Client: client})
	assert.NoError(t, err)
	return tb
}

func textUpdate(text string, sender *tele.User, chat *tele.Chat) tele.Update {
	return tele.Update{Message: &tele.Message{Text: text, Sender: sender, Chat: chat}}
}

// dbWithConnInfo embeds the mock but overrides GetConnectionInfo, so the
// end-to-end DB-secret redaction chain (New -> buildAdminCommands ->
// logSecrets -> LogsCommand -> sendMessage) can be exercised.
type dbWithConnInfo struct {
	*repository.ZbotDatabaseMock
	conn string
}

func (d dbWithConnInfo) GetConnectionInfo() string { return d.conn }

func TestRegisterAdminCommands(t *testing.T) {
	// /logs reads DefaultLogsPath ("zbot.log") relative to the working dir.
	t.Chdir(t.TempDir())

	const botToken = "123456789:AAEconfiguredBotToken0123456789abcdef"
	const leakedToken = "987654321:AAFunconfiguredLeakedToken0123456789"
	const dbConnInfo = "DB: /var/secret/bot_file.db"
	const rawDBPath = "/var/secret/bot_file.db"

	// 15 logfmt entries; the latest 10 (#6..#15) contain the configured bot
	// token inside msg and an unconfigured token in an unknown key; entry #10
	// additionally carries the raw DB path.
	var sb strings.Builder
	for i := 1; i <= 15; i++ {
		if i >= 6 {
			msg := fmt.Sprintf("entry %d token=%s", i, botToken)
			if i == 10 {
				msg += " db=" + rawDBPath
			}
			fmt.Fprintf(&sb, "time=2026-01-01T00:00:%02dZ level=INFO msg=\"%s\" leaked=%s user=admin\n",
				i, msg, leakedToken)
		} else {
			fmt.Fprintf(&sb, "time=2026-01-01T00:00:%02dZ level=INFO msg=\"entry %d\"\n", i, i)
		}
	}
	if err := os.WriteFile("zbot.log", []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	db := dbWithConnInfo{&repository.ZbotDatabaseMock{}, dbConnInfo}
	b, err := New(Config{Admins: []int64{123}, Token: botToken}, db)
	assert.NoError(t, err)
	b.admins = []Admin{{ID: 123, Username: "admin"}}

	// telebot runs handlers in their own goroutine, so collect sends on a
	// channel and synchronize with collect/assertNoSends.
	sent := make(chan sentMessage, 100)
	tb := newOfflineBot(t, sent, nil, false)
	b.registerAdminCommands(tb)

	collect := func(n int) []sentMessage {
		t.Helper()
		msgs := make([]sentMessage, 0, n)
		for i := 0; i < n; i++ {
			select {
			case m := <-sent:
				msgs = append(msgs, m)
			case <-time.After(2 * time.Second):
				t.Fatalf("timed out waiting for message #%d (got %d)", i+1, len(msgs))
			}
		}
		return msgs
	}
	assertNoSends := func() {
		t.Helper()
		select {
		case m := <-sent:
			t.Fatalf("unexpected sendMessage: %+v", m)
		case <-time.After(150 * time.Millisecond):
		}
	}

	admin := &tele.User{ID: 123, Username: "admin"}
	privateChat := &tele.Chat{ID: 123, Type: "private"}
	groupChat := &tele.Chat{ID: -100, Type: "group", Title: "group"}

	// /logs in private chat from an admin: exactly the 10 LATEST entries
	// (#6..#15), one message each, in chronological order, to the admin chat.
	tb.ProcessUpdate(textUpdate("/logs", admin, privateChat))
	msgs := collect(10)
	assertNoSends() // no 11th message

	for i, m := range msgs {
		entry := i + 6
		if m.ChatID != "123" {
			t.Errorf("message %d: expected chat_id 123, got %q", i, m.ChatID)
		}
		if !strings.Contains(m.Text, fmt.Sprintf("entry %d", entry)) {
			t.Errorf("message %d: expected entry %d in order, got %q", i, entry, m.Text)
		}
		if strings.Contains(m.Text, botToken) || strings.Contains(m.Text, leakedToken) || strings.Contains(m.Text, rawDBPath) {
			t.Errorf("message %d leaks a secret: %q", i, m.Text)
		}
		if entry >= 6 && !strings.Contains(m.Text, "****") {
			t.Errorf("message %d should contain redaction placeholder: %q", i, m.Text)
		}
		if !strings.Contains(m.Text, "user=admin") {
			t.Errorf("message %d should keep allowlisted key user: %q", i, m.Text)
		}
	}
	if strings.Contains(msgs[9].Text, "entry 16") || strings.Contains(msgs[0].Text, `msg="entry 5"`) {
		t.Errorf("wrong tail window: first=%q last=%q", msgs[0].Text, msgs[9].Text)
	}
	// The entry carrying the raw DB path must be redacted to ****.
	if !strings.Contains(msgs[4].Text, "entry 10") || !strings.Contains(msgs[4].Text, "****") {
		t.Errorf("entry 10 should be sent with the DB path redacted: %q", msgs[4].Text)
	}

	// Appending a new entry and invoking /logs again reflects it immediately:
	// entry #16 becomes the last message, entry #6 drops out.
	f, err := os.OpenFile("zbot.log", os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprintf(f, "time=2026-01-01T00:01:00Z level=INFO msg=\"entry 16\"\n")
	f.Close()

	tb.ProcessUpdate(textUpdate("/logs", admin, privateChat))
	msgs2 := collect(10)
	if !strings.Contains(msgs2[9].Text, "entry 16") {
		t.Errorf("latest appended entry should be the last message, got %q", msgs2[9].Text)
	}
	// Non-vacuous: entry 7's msg is "entry 7 token=...", so "entry 6" would
	// only appear if the oldest entry of the previous window had leaked.
	if !strings.Contains(msgs2[0].Text, "entry 7") || strings.Contains(msgs2[0].Text, "entry 6") {
		t.Errorf("expected first message of second window to be entry 7, got %q", msgs2[0].Text)
	}

	// /logs in a group chat: ignored without any response.
	tb.ProcessUpdate(textUpdate("/logs", admin, groupChat))
	assertNoSends()

	// /logs from a non-admin in private chat: ignored without any response.
	tb.ProcessUpdate(textUpdate("/logs", &tele.User{ID: 999, Username: "intruder"}, &tele.Chat{ID: 999, Type: "private"}))
	assertNoSends()

	// /ping in private chat from an admin: exactly one message with the pong.
	tb.ProcessUpdate(textUpdate("/ping", admin, privateChat))
	ping := collect(1)
	if ping[0].Text != "pong!!" || ping[0].ChatID != "123" {
		t.Errorf("unexpected /ping response: %+v", ping[0])
	}

	// /ping in a group chat: ignored without any response.
	tb.ProcessUpdate(textUpdate("/ping", admin, groupChat))
	assertNoSends()

	// /help in private chat from an admin: one message listing the commands.
	tb.ProcessUpdate(textUpdate("/help", admin, privateChat))
	help := collect(1)
	for _, cmd := range []string{"/logs", "/ping", "/version"} {
		if !strings.Contains(help[0].Text, cmd) {
			t.Errorf("/help should list %s, got %q", cmd, help[0].Text)
		}
	}

	// A failing send inside the handler must not crash the bot; the failure
	// is signalled deterministically via the failed channel (no time.Sleep).
	failed := make(chan struct{}, 1)
	tbErr := newOfflineBot(t, make(chan sentMessage, 10), failed, true)
	b.registerAdminCommands(tbErr)
	tbErr.ProcessUpdate(textUpdate("/ping", admin, privateChat))
	select {
	case <-failed:
	case <-time.After(2 * time.Second):
		t.Fatal("expected the failing send to be attempted")
	}
}
