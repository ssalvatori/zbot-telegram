package command

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/ssalvatori/zbot-telegram/repository"
)

const LogsHelpMessage = "/logs - show the last log entries (admins, private chat)"
const LogsDescription = "Reads the plain text log file and returns its last 10 lines, one message per entry."
const logsDefaultLimit = 10

// logsEmptyMessage is returned when the log file exists but has no entries.
const logsEmptyMessage = "No log entries yet."

// logsReadErrorMessage is the generic user-facing message returned when the
// log file cannot be read. The real error is only logged, never sent to
// Telegram (it may contain internal paths or other sensitive details).
const logsReadErrorMessage = "Could not read logs."

// DefaultLogsPath is the fixed file the bot writes its logs to (see setupLog
// in main.go) and that the /logs command reads back.
const DefaultLogsPath = "zbot.log"

const telegramMaxMessageLength = 4000 // Telegram's maximum message length is 4096 characters, but we leave some room for the truncation message and other formatting.

// redactedPlaceholder replaces any secret information found in log entries.
const redactedPlaceholder = "****"

// telegramTokenPattern matches Telegram bot tokens (e.g. 123456789:AAE...),
// including URL-encoded colons (%3A), that can leak into log lines, for
// example inside API error URLs.
var telegramTokenPattern = regexp.MustCompile(`\d+(?::|%3[Aa])[A-Za-z0-9_-]{30,}`)

// urlCredentialsPattern matches user:password credentials embedded in
// URLs/DSNs (scheme://user:pass@host).
var urlCredentialsPattern = regexp.MustCompile(`://[^/\s:]+:[^/\s@]+@`)

// bearerTokenPattern matches Authorization bearer tokens.
var bearerTokenPattern = regexp.MustCompile(`(?i)(bearer\s+)[A-Za-z0-9._~+/=-]+`)

// logsCommandPattern matches the /logs command (and the legacy !logs form).
var logsCommandPattern = regexp.MustCompile(`^(?:/|!)logs$`)

// safeLogKeys is the allowlist of slog attribute keys that /logs may export.
// Any other key found in a logfmt line has its value redacted to ****.
var safeLogKeys = map[string]bool{
	"time": true, "level": true, "msg": true, "err": true,
	"version": true, "buildtime": true, "githash": true,
	"engine": true, "limit": true, "user": true, "username": true,
	"admin_id": true, "admin_ids": true, "admin_username": true, "user_id": true,
	"chat_id": true, "chat_type": true, "channel": true, "channelid": true,
	"private": true, "cmd": true, "ignore": true, "key": true,
	"message_id": true, "module": true, "modules": true,
	"text_len": true, "duration": true,
}

type LogsCommand struct {
	Path string
	// Secrets are values that must never be sent back in plaintext (e.g. the
	// bot token or the database connection string). Every occurrence is
	// replaced with ****.
	Secrets []string
}

func (handler *LogsCommand) ShowHelp(args ...string) string { return LogsHelpMessage }
func (handler *LogsCommand) ShowDescription() string        { return LogsDescription }

func (handler *LogsCommand) ProcessText(text string, u repository.User, channelID uint, channelName string, private bool, isCommand bool) (string, error) {
	entries, err := handler.Entries(text, u, channelID, channelName, private, isCommand)
	if err != nil {
		return "", err
	}
	return truncateMessage(strings.Join(entries, "\n"), telegramMaxMessageLength), nil
}

// Entries implements EntryCommand: it returns the last log entries as
// separate messages (one entry per message) so the caller can send each
// entry in its own Telegram message.
func (handler *LogsCommand) Entries(text string, u repository.User, channelID uint, channelName string, private bool, isCommand bool) ([]string, error) {

	if !isCommand && !logsCommandPattern.MatchString(text) {
		return nil, ErrNextCommand
	}

	entries, err := handler.readLogs()
	if err != nil {
		slog.Error("read logs error", "err", err)
		return []string{logsReadErrorMessage}, nil
	}
	// Log only after readLogs finished, so this very invocation does not
	// displace one of the latest entries.
	slog.Info("fetching log entries", "limit", logsDefaultLimit, "user", u.Username)

	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		out = append(out, truncateMessage(entry, telegramMaxMessageLength))
	}
	return out, nil
}

// redactSecrets replaces every configured secret and any recognizable
// credential pattern (Telegram token, URL-embedded credentials, bearer
// token) found in line with the redaction placeholder.
func redactSecrets(line string, secrets []string) string {
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		line = strings.ReplaceAll(line, secret, redactedPlaceholder)
	}
	line = telegramTokenPattern.ReplaceAllString(line, redactedPlaceholder)
	line = urlCredentialsPattern.ReplaceAllString(line, "://"+redactedPlaceholder+"@")
	line = bearerTokenPattern.ReplaceAllString(line, "${1}"+redactedPlaceholder)
	return line
}

// sanitizeLogLine parses a slog TextHandler (logfmt) line and keeps only the
// allowlisted keys; every other key's value is redacted to ****. Lines that
// are not logfmt (e.g. plain text) are returned unchanged — redactSecrets is
// still applied afterwards as a final pass.
func sanitizeLogLine(line string) string {
	attrs, ok := parseLogfmt(line)
	if !ok {
		return line
	}
	var b strings.Builder
	for _, a := range attrs {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(a.key) // key kept in its original (possibly quoted) form
		b.WriteByte('=')
		if safeLogKeys[strings.ToLower(unquoteLogKey(a.key))] {
			b.WriteString(a.value)
		} else {
			b.WriteString(redactedPlaceholder)
		}
	}
	return b.String()
}

type logAttr struct{ key, value string }

// scanQuoted returns the index just past the closing quote of the quoted
// string starting at line[start] (which must be '"'), honoring \" and \\ escapes.
func scanQuoted(line string, start int) (int, bool) {
	i := start + 1
	for i < len(line) {
		if line[i] == '\\' && i+1 < len(line) {
			i += 2
			continue
		}
		if line[i] == '"' {
			return i + 1, true
		}
		i++
	}
	return 0, false
}

// unquoteLogKey returns the unquoted, unescaped form of a (possibly quoted)
// logfmt key, for allowlist lookups.
func unquoteLogKey(key string) string {
	if len(key) >= 2 && key[0] == '"' {
		if unquoted, err := strconv.Unquote(key); err == nil {
			return unquoted
		}
	}
	return key
}

// parseLogfmt parses "key=value key=\"quoted value\" ..." as emitted by
// slog.NewTextHandler. Keys may themselves be quoted (slog quotes keys
// containing spaces, '=' or '"'); quoted values may contain escaped
// quotes/backslashes and are kept verbatim (quotes included). ok is false
// when the line is not well-formed logfmt (bare words, empty keys,
// unterminated quotes, trailing garbage after a quoted value, ...).
func parseLogfmt(line string) ([]logAttr, bool) {
	var attrs []logAttr
	i, n := 0, len(line)
	for i < n {
		for i < n && line[i] == ' ' {
			i++
		}
		if i >= n {
			break
		}
		var key string
		if line[i] == '"' {
			end, ok := scanQuoted(line, i)
			if !ok {
				return nil, false
			}
			key = line[i:end]
			i = end
			if i >= n || line[i] != '=' {
				return nil, false // quoted key not followed by '='
			}
			i++
		} else {
			start := i
			for i < n && line[i] != '=' && line[i] != ' ' {
				i++
			}
			if i >= n || line[i] != '=' {
				return nil, false // bare word, not key=value
			}
			key = line[start:i]
			i++
		}
		if unquoteLogKey(key) == "" {
			return nil, false // empty key
		}
		var value string
		if i < n && line[i] == '"' {
			end, ok := scanQuoted(line, i)
			if !ok {
				return nil, false // unterminated quote
			}
			value = line[i:end]
			i = end
			if i < n && line[i] != ' ' {
				return nil, false // trailing garbage after quoted value
			}
		} else {
			vstart := i
			for i < n && line[i] != ' ' {
				i++
			}
			value = line[vstart:i]
		}
		attrs = append(attrs, logAttr{key: key, value: value})
	}
	if len(attrs) == 0 {
		return nil, false
	}
	return attrs, true
}

// truncateMessage truncates a message to at most maxLength runes (never
// splitting a multi-byte UTF-8 rune), keeping the tail and appending an
// ellipsis if truncation occurs.
func truncateMessage(msg string, maxLength int) string {
	if maxLength < 0 {
		maxLength = 0
	}
	runes := []rune(msg)
	if len(runes) <= maxLength {
		return msg
	}
	return string(runes[len(runes)-maxLength:]) + "... (truncated)"
}

const (
	tailInitialWindow = 64 * 1024   // start by reading the last 64 KiB
	tailMaxWindow     = 1024 * 1024 // hard cap: never read more than 1 MiB per /logs call
)

// readLogs returns the logsDefaultLimit most recent non-empty log lines in
// chronological order (latest last). It reads only a bounded tail window of
// the file instead of loading the whole file into memory, and sanitizes and
// redacts only the selected entries.
func (handler *LogsCommand) readLogs() ([]string, error) {
	f, err := os.Open(handler.Path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []string{logsEmptyMessage}, nil
		}
		return nil, fmt.Errorf("read log file: %w", err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("read log file: %w", err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("read log file: %s is a directory", handler.Path)
	}
	size := info.Size()
	if size == 0 {
		return []string{logsEmptyMessage}, nil
	}

	// Never read more than the file holds or the hard cap, whichever is smaller.
	maxWindow := min(size, int64(tailMaxWindow))
	window := min(size, int64(tailInitialWindow))

	var entries []string
	for {
		offset := size - window
		if offset < 0 {
			offset = 0
		}
		buf := make([]byte, window)
		n, err := f.ReadAt(buf, offset)
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("read log file: %w", err)
		}
		data := buf[:n]
		if offset > 0 {
			// The first bytes of a mid-file window are almost certainly a
			// partial line: discard everything up to and including the
			// first \n so a half-line is never returned as an entry.
			if idx := bytes.IndexByte(data, '\n'); idx >= 0 {
				data = data[idx+1:]
			} else if window < maxWindow {
				// The whole window is a single partial line: grow and retry.
				window = min(window*2, maxWindow)
				continue
			}
			// else: window is at the cap; accept the partial tail line.
		}
		entries = entries[:0]
		for _, l := range strings.Split(string(data), "\n") {
			l = strings.TrimSuffix(l, "\r")
			if l != "" {
				entries = append(entries, l)
			}
		}
		if len(entries) >= logsDefaultLimit || offset == 0 || window >= maxWindow {
			break
		}
		window = min(window*2, maxWindow)
	}

	if len(entries) == 0 {
		return []string{logsEmptyMessage}, nil
	}
	if len(entries) > logsDefaultLimit {
		entries = entries[len(entries)-logsDefaultLimit:]
	}

	// Sanitize and redact only the final selected entries, not the whole file.
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, redactSecrets(sanitizeLogLine(e), handler.Secrets))
	}
	return out, nil
}
