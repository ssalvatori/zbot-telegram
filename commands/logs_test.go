package command

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

func writeLogFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "zbot.log")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLogsCommandShow(t *testing.T) {
	c := &LogsCommand{}
	if got, want := c.ShowHelp(), LogsHelpMessage; got != want {
		t.Fatalf("ShowHelp = %q, want %q", got, want)
	}
	if got, want := c.ShowDescription(), LogsDescription; got != want {
		t.Fatalf("ShowDescription = %q, want %q", got, want)
	}
}

func TestLogsCommandReadsLastLines(t *testing.T) {
	entries := make([]string, 0, 25)
	for i := 1; i <= 25; i++ {
		entries = append(entries, "line "+string(rune('A'+i-1)))
	}
	path := writeLogFile(t, strings.Join(entries, "\n")+"\n")

	c := &LogsCommand{Path: path}
	out, err := c.ProcessText("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatalf("ProcessText returned error: %v", err)
	}

	gotLines := strings.Split(out, "\n")
	if len(gotLines) != logsDefaultLimit {
		t.Fatalf("expected %d lines, got %d", logsDefaultLimit, len(gotLines))
	}
	if want := "line " + string(rune('A'+25-logsDefaultLimit)); gotLines[0] != want {
		t.Fatalf("first kept line should be %q, got %q", want, gotLines[0])
	}

	// Default limit is logsDefaultLimit regardless of the file size.
	again, _ := (&LogsCommand{Path: path}).ProcessText("", userTest, 1, "chat", true, true)
	if again != out {
		t.Errorf("expected same output on a second read; got %d lines", strings.Count(again, "\n")+1)
	}
}

func TestLogsCommandEmptyFile(t *testing.T) {
	c := &LogsCommand{Path: writeLogFile(t, "")}
	out, err := c.ProcessText("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatalf("ProcessText returned error: %v", err)
	}
	if out != "No log entries yet." {
		t.Errorf("got %q", out)
	}
}

func TestLogsCommandBlankLinesOnly(t *testing.T) {
	c := &LogsCommand{Path: writeLogFile(t, "\n\n\n")}
	out, err := c.Entries("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatalf("Entries returned error: %v", err)
	}
	if len(out) != 1 || out[0] != "No log entries yet." {
		t.Errorf("got %v", out)
	}
}

func TestLogsCommandMissingFile(t *testing.T) {
	c := &LogsCommand{Path: filepath.Join(t.TempDir(), "does-not-exist.log")}
	out, err := c.ProcessText("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatalf("ProcessText returned error on missing file: %v", err)
	}
	if out != "No log entries yet." {
		t.Errorf("got %q", out)
	}
}

func TestLogsCommandDirectoryPath(t *testing.T) {
	// A directory as Path fails with a non-ErrNotExist error: the admin gets
	// the generic message, not "No log entries yet." and not the raw error.
	c := &LogsCommand{Path: t.TempDir()}

	out, err := c.ProcessText("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatalf("ProcessText should swallow the I/O error, got: %v", err)
	}
	if out != "Could not read logs." {
		t.Errorf("ProcessText got %q", out)
	}

	entries, err := c.Entries("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatalf("Entries should swallow the I/O error, got: %v", err)
	}
	if len(entries) != 1 || entries[0] != "Could not read logs." {
		t.Errorf("Entries got %v", entries)
	}
}

func TestLogsCommandNotInvokedAsCommand(t *testing.T) {
	c := &LogsCommand{Path: filepath.Join(t.TempDir(), "zbot.log")}
	_, err := c.ProcessText("hello", userTest, 1, "chat", true, false)
	if wantErr := ErrNextCommand; !strings.Contains(err.Error(), wantErr.Error()) {
		t.Errorf("got error %v, expected %v", err, wantErr)
	}
}

func TestLogsCommandSlashPattern(t *testing.T) {
	c := &LogsCommand{Path: writeLogFile(t, "some entry\n")}
	out, err := c.ProcessText("/logs", userTest, 1, "chat", true, false)
	if err != nil {
		t.Fatalf("ProcessText returned error for /logs: %v", err)
	}
	if out != "some entry" {
		t.Errorf("got %q", out)
	}
}

func TestLogsCommandRedactsSecrets(t *testing.T) {
	secretToken := "123456789:AAEsecrettokenvalue0123456789abcdef"
	dbConn := "DB: /var/secret/bot_file.db"
	content := "starting bot with token " + secretToken + "\n" +
		"Database connection " + dbConn + "\n" +
		"plain line without secrets\n"
	c := &LogsCommand{Path: writeLogFile(t, content), Secrets: []string{secretToken, dbConn}}

	out, err := c.ProcessText("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatalf("ProcessText returned error: %v", err)
	}

	if strings.Contains(out, secretToken) {
		t.Errorf("output still contains the bot token: %q", out)
	}
	if strings.Contains(out, dbConn) {
		t.Errorf("output still contains the db connection string: %q", out)
	}
	if strings.Count(out, "****") != 2 {
		t.Errorf("expected 2 redacted placeholders, got output: %q", out)
	}
	if !strings.Contains(out, "plain line without secrets") {
		t.Errorf("non-secret line should be untouched: %q", out)
	}
}

func TestLogsCommandRedactsRawDBPath(t *testing.T) {
	// Secrets carry both the formatted ("DB: /path") and raw ("/path") forms;
	// a log line containing the bare path must still be redacted.
	connInfo := "DB: /var/secret/bot_file.db"
	rawPath := strings.TrimPrefix(connInfo, "DB: ")
	content := "Connecting to database at /var/secret/bot_file.db now\nplain line\n"
	c := &LogsCommand{Path: writeLogFile(t, content), Secrets: []string{connInfo, rawPath}}

	out, err := c.ProcessText("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatalf("ProcessText returned error: %v", err)
	}
	if strings.Contains(out, "/var/secret/bot_file.db") {
		t.Errorf("raw db path leaked: %q", out)
	}
	if !strings.Contains(out, "****") || !strings.Contains(out, "plain line") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestLogsCommandRedactsTokenPattern(t *testing.T) {
	// Tokens that were NOT passed in Secrets must still be masked, in both
	// plain and URL-encoded form.
	content := "api call to https://api.telegram.org/bot987654321:AAFleakedtokenvalue0123456789abcdef failed\n" +
		"encoded https://api.telegram.org/bot555555555%3AAencodedtokenvalue0123456789ab failed\n"
	c := &LogsCommand{Path: writeLogFile(t, content)}

	out, err := c.ProcessText("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatalf("ProcessText returned error: %v", err)
	}

	if strings.Contains(out, "987654321:AAF") || strings.Contains(out, "555555555%3A") {
		t.Errorf("token pattern was not redacted: %q", out)
	}
	if strings.Count(out, "****") != 2 {
		t.Errorf("expected 2 redaction placeholders, got: %q", out)
	}
}

func TestLogsCommandRedactsUrlCredentialsAndBearer(t *testing.T) {
	content := "dsn postgres://admin:s3cretP4ss@db.internal:5432/bot failed\n" +
		"request Authorization: Bearer abcdef123456._-~+/= failed\n"
	c := &LogsCommand{Path: writeLogFile(t, content)}

	out, err := c.Entries("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatalf("Entries returned error: %v", err)
	}
	joined := strings.Join(out, "\n")
	if strings.Contains(joined, "s3cretP4ss") || strings.Contains(joined, "abcdef123456") {
		t.Errorf("credentials leaked: %q", joined)
	}
	if !strings.Contains(joined, "://****@db.internal") {
		t.Errorf("URL credentials not redacted: %q", joined)
	}
	if !strings.Contains(joined, "Bearer ****") {
		t.Errorf("bearer token not redacted: %q", joined)
	}
}

func TestLogsCommandSanitizesLogfmtKeys(t *testing.T) {
	line := `time=2026-01-01T00:00:00Z level=INFO msg="user login" token=abc123 file=/secret.db user=admin chat_id=42`
	c := &LogsCommand{Path: writeLogFile(t, line+"\n")}

	out, err := c.Entries("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatalf("Entries returned error: %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(out))
	}
	got := out[0]
	// Allowlisted keys stay readable.
	for _, want := range []string{`msg="user login"`, "user=admin", "chat_id=42", "level=INFO", "time=2026-01-01T00:00:00Z"} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in output, got %q", want, got)
		}
	}
	// Unknown/sensitive keys are redacted.
	for _, unwanted := range []string{"abc123", "/secret.db"} {
		if strings.Contains(got, unwanted) {
			t.Errorf("sensitive value %q leaked: %q", unwanted, got)
		}
	}
	for _, want := range []string{"token=****", "file=****"} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in output, got %q", want, got)
		}
	}
}

func TestLogsCommandEntriesSeparateMessages(t *testing.T) {
	entries := make([]string, 0, 25)
	for i := 1; i <= 25; i++ {
		entries = append(entries, "line "+string(rune('A'+i-1)))
	}
	c := &LogsCommand{Path: writeLogFile(t, strings.Join(entries, "\n")+"\n")}

	out, err := c.Entries("/logs", userTest, 1, "chat", true, false)
	if err != nil {
		t.Fatalf("Entries returned error: %v", err)
	}

	if len(out) != logsDefaultLimit {
		t.Fatalf("expected %d separate entries, got %d", logsDefaultLimit, len(out))
	}
	if want := "line " + string(rune('A'+25-logsDefaultLimit)); out[0] != want {
		t.Errorf("first entry should be %q, got %q", want, out[0])
	}
	if want := "line " + string(rune('A'+25-1)); out[len(out)-1] != want {
		t.Errorf("last entry should be %q, got %q", want, out[len(out)-1])
	}
}

func TestLogsCommandEntriesRedacted(t *testing.T) {
	secret := "supersecretvalue"
	c := &LogsCommand{Path: writeLogFile(t, "token is "+secret+"\n"), Secrets: []string{secret}}

	out, err := c.Entries("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatalf("Entries returned error: %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(out))
	}
	if strings.Contains(out[0], secret) || !strings.Contains(out[0], "****") {
		t.Errorf("entry not redacted: %q", out[0])
	}
}

func TestLogsCommandEntriesNotInvoked(t *testing.T) {
	c := &LogsCommand{Path: filepath.Join(t.TempDir(), "zbot.log")}
	_, err := c.Entries("hello", userTest, 1, "chat", true, false)
	if wantErr := ErrNextCommand; !strings.Contains(err.Error(), wantErr.Error()) {
		t.Errorf("got error %v, expected %v", err, wantErr)
	}
}

func TestLogsCommandLargeFileReturnsLatestTail(t *testing.T) {
	// 5000 lines of ~60 bytes each (> 256 KiB) forces the bounded tail reader
	// past its initial window.
	var sb strings.Builder
	for i := 1; i <= 5000; i++ {
		fmt.Fprintf(&sb, "line %04d %s\n", i, strings.Repeat("x", 50))
	}
	c := &LogsCommand{Path: writeLogFile(t, sb.String())}

	out, err := c.Entries("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatalf("Entries returned error: %v", err)
	}
	if len(out) != logsDefaultLimit {
		t.Fatalf("expected %d entries, got %d", logsDefaultLimit, len(out))
	}
	if want := "line 4991 "; !strings.HasPrefix(out[0], want) {
		t.Errorf("first entry should start with %q, got %q", want, out[0])
	}
	if want := "line 5000 "; !strings.HasPrefix(out[len(out)-1], want) {
		t.Errorf("last entry should start with %q, got %q", want, out[len(out)-1])
	}
	for _, e := range out {
		if strings.HasPrefix(e, "line 0001 ") || strings.HasPrefix(e, "line 4990 ") {
			t.Errorf("stale/old entry included: %q", e)
		}
	}
}

func TestLogsCommandAppendReflectsNewEntries(t *testing.T) {
	path := writeLogFile(t, "entry 1\nentry 2\n")
	c := &LogsCommand{Path: path}

	first, err := c.Entries("", userTest, 1, "chat", true, true)
	if err != nil || len(first) != 2 {
		t.Fatalf("first read: %v %v", first, err)
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("entry 3\n"); err != nil {
		t.Fatal(err)
	}
	f.Close()

	second, err := c.Entries("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatalf("second read error: %v", err)
	}
	if len(second) != 3 || second[2] != "entry 3" {
		t.Errorf("newly appended entry not reflected: %v", second)
	}
}

func TestLogsCommandNoTrailingNewline(t *testing.T) {
	c := &LogsCommand{Path: writeLogFile(t, "first\nsecond")}
	out, err := c.Entries("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 || out[0] != "first" || out[1] != "second" {
		t.Errorf("got %v", out)
	}
}

func TestLogsCommandCRLF(t *testing.T) {
	c := &LogsCommand{Path: writeLogFile(t, "first\r\nsecond\r\n")}
	out, err := c.Entries("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 || out[0] != "first" || out[1] != "second" {
		t.Errorf("CRLF not normalized: %v", out)
	}
}

func TestLogsCommandSmallFileLongLines(t *testing.T) {
	// ~70 KiB file with only 8 long lines: the 64 KiB initial window finds
	// fewer than 10 entries, so the window must grow — clamped to the file
	// size (70 KiB), not to 128 KiB — and all 8 lines come back in order.
	var sb strings.Builder
	for i := 1; i <= 8; i++ {
		// Marker at the end of the line: Entries keeps the tail of each
		// (over-long) line when truncating, so the marker survives.
		fmt.Fprintf(&sb, "%s line %d\n", strings.Repeat("x", 8700), i)
	}
	c := &LogsCommand{Path: writeLogFile(t, sb.String())}

	out, err := c.Entries("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 8 {
		t.Fatalf("expected all 8 lines, got %d", len(out))
	}
	if !strings.Contains(out[0], "line 1") || !strings.Contains(out[7], "line 8") {
		t.Errorf("wrong window: first ends %q, last ends %q", out[0][max(0, len(out[0])-25):], out[7][max(0, len(out[7])-25):])
	}
}

func TestLogsCommandVeryLongSingleLine(t *testing.T) {
	// A single line larger than the 1 MiB hard cap: bounded, no hang, valid output.
	huge := strings.Repeat("y", 1500*1024)
	c := &LogsCommand{Path: writeLogFile(t, huge)}
	out, err := c.Entries("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(out))
	}
	if !utf8.ValidString(out[0]) {
		t.Errorf("entry is not valid UTF-8")
	}
	if len(out[0]) > tailMaxWindow+len("... (truncated)")+logsDefaultLimit {
		t.Errorf("entry exceeds the tail window cap: %d bytes", len(out[0]))
	}

	// A line larger than the initial 64 KiB window but under the cap is
	// returned whole (the window grows to fit it), then per-message truncated.
	big := strings.Repeat("z", 100*1024)
	c2 := &LogsCommand{Path: writeLogFile(t, big+"\n")}
	out2, err := c2.Entries("", userTest, 1, "chat", true, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(out2) != 1 || out2[0] != truncateMessage(big, telegramMaxMessageLength) {
		t.Errorf("100 KiB line should be read whole (then truncated), got %d bytes", len(out2))
	}
}

func TestTruncateMessage(t *testing.T) {
	tests := []struct {
		name      string
		msg       string
		maxLength int
		want      string
	}{
		{
			name:      "shorter than max returns unchanged",
			msg:       "hello",
			maxLength: 10,
			want:      "hello",
		},
		{
			name:      "exactly max length returns unchanged",
			msg:       "12345",
			maxLength: 5,
			want:      "12345",
		},
		{
			name:      "longer than max is truncated from the end",
			msg:       "abcdefghij",
			maxLength: 5,
			want:      "fghij... (truncated)",
		},
		{
			name:      "empty string",
			msg:       "",
			maxLength: 10,
			want:      "",
		},
		{
			name:      "zero max length truncates everything",
			msg:       "hello",
			maxLength: 0,
			want:      "... (truncated)",
		},
		{
			name:      "negative max length does not panic",
			msg:       "hello",
			maxLength: -3,
			want:      "... (truncated)",
		},
		{
			name:      "multibyte characters counted by runes not bytes",
			msg:       "héllo wörld",
			maxLength: 5,
			want:      "wörld... (truncated)",
		},
		{
			name:      "multibyte with maxLength 4 does not split ö",
			msg:       "héllo wörld",
			maxLength: 4,
			want:      "örld... (truncated)",
		},
		{
			name:      "4-byte emoji",
			msg:       "a🔥🚀✨",
			maxLength: 2,
			want:      "🚀✨... (truncated)",
		},
		{
			name:      "CJK characters",
			msg:       "ログエントリ",
			maxLength: 3,
			want:      "ントリ... (truncated)",
		},
		{
			name:      "single character longer than max",
			msg:       "x",
			maxLength: 0,
			want:      "... (truncated)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := truncateMessage(tt.msg, tt.maxLength)
			assert.Equal(t, tt.want, got)
			assert.True(t, utf8.ValidString(got), "truncated output must be valid UTF-8, got %q", got)
		})
	}
}

func TestRedactSecrets(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		secrets []string
		want    string
	}{
		{name: "no secrets", line: "hello", secrets: nil, want: "hello"},
		{name: "empty secret ignored", line: "hello", secrets: []string{""}, want: "hello"},
		{name: "configured secret masked", line: "token abc123 done", secrets: []string{"abc123"}, want: "token **** done"},
		{name: "multiple occurrences", line: "abc123 and abc123", secrets: []string{"abc123"}, want: "**** and ****"},
		{name: "token pattern masked", line: "url bot123456789:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA end", secrets: nil, want: "url bot**** end"},
		{name: "url-encoded token pattern masked", line: "url bot123456789%3AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA end", secrets: nil, want: "url bot**** end"},
		{name: "short token-like string untouched", line: "ratio 12:34 ok", secrets: nil, want: "ratio 12:34 ok"},
		{name: "url credentials masked", line: "dsn http://user:pass@host/db", secrets: nil, want: "dsn http://****@host/db"},
		{name: "bearer token masked", line: "hdr Authorization: Bearer abc123XYZ._-", secrets: nil, want: "hdr Authorization: Bearer ****"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, redactSecrets(tt.line, tt.secrets))
		})
	}
}

func TestParseLogfmt(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		wantOK  bool
		wantLen int
	}{
		{name: "simple", line: "time=2026-01-01T00:00:00Z level=INFO msg=hello", wantOK: true, wantLen: 3},
		{name: "quoted value with spaces", line: `time=2026-01-01T00:00:00Z msg="hello world" err=none`, wantOK: true, wantLen: 3},
		{name: "quoted value with escaped quote", line: `msg="say \"hi\" now"`, wantOK: true, wantLen: 1},
		{name: "quoted key with spaces", line: `time=2026-01-01T00:00:00Z msg=x "for admin_username"=alice`, wantOK: true, wantLen: 3},
		{name: "quoted key with escaped quote", line: `"a\"b"=v msg=x`, wantOK: true, wantLen: 2},
		{name: "empty key rejected", line: "=value msg=x", wantOK: false},
		{name: "empty quoted key rejected", line: `""=v msg=x`, wantOK: false},
		{name: "trailing garbage after quoted value rejected", line: `msg="hi"extra=baz`, wantOK: false},
		{name: "quoted key not followed by equals rejected", line: `"some key" v=x`, wantOK: false},
		{name: "bare word is not logfmt", line: "just some plain text", wantOK: false},
		{name: "unterminated quote", line: `msg="oops`, wantOK: false},
		{name: "empty line", line: "", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attrs, ok := parseLogfmt(tt.line)
			assert.Equal(t, tt.wantOK, ok)
			if tt.wantOK {
				assert.Len(t, attrs, tt.wantLen)
			}
		})
	}
}

func TestSanitizeLogLine(t *testing.T) {
	tests := []struct {
		name string
		line string
		want string
	}{
		{
			name: "allowlisted keys kept, others redacted",
			line: `time=2026-01-01T00:00:00Z level=INFO msg="hi there" password=hunter2 user=bob`,
			want: `time=2026-01-01T00:00:00Z level=INFO msg="hi there" password=**** user=bob`,
		},
		{
			name: "non-logfmt line returned unchanged",
			line: "plain text line",
			want: "plain text line",
		},
		{
			name: "key matching is case-insensitive",
			line: `level=INFO MSG="shouty" TOKEN=xyz`,
			want: `level=INFO MSG="shouty" TOKEN=****`,
		},
		{
			name: "quoted key bypasses nothing: unknown quoted key and secret redacted",
			line: `time=2026-01-01T00:00:00Z level=DEBUG msg="Registering command" cmd=/logs "for admin_username"=alice secret=hunter2`,
			want: `time=2026-01-01T00:00:00Z level=DEBUG msg="Registering command" cmd=/logs "for admin_username"=**** secret=****`,
		},
		{
			name: "text_len is allowlisted and preserved",
			line: `time=2026-01-01T00:00:00Z level=DEBUG msg="message received" chat_id=1 chat_type=private text_len=42`,
			want: `time=2026-01-01T00:00:00Z level=DEBUG msg="message received" chat_id=1 chat_type=private text_len=42`,
		},
		{
			name: "filename and chat are not exported",
			line: `time=2026-01-01T00:00:00Z level=INFO msg="Reading file" filename=/etc/zbot.conf chat=secretchat`,
			want: `time=2026-01-01T00:00:00Z level=INFO msg="Reading file" filename=**** chat=****`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, sanitizeLogLine(tt.line))
		})
	}
}
