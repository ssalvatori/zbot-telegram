# Zbot Architecture

To simplify the boilerplate code, the domains struct like `User` and `Channel`
will be tagged with GORM tags.

## Logging and secret redaction

Logging is defense-in-depth with **two layers**: secrets are redacted at
emission time (before a log line is written) and again at export time (when the
`/logs` admin command reads the log file back).

```text
EMISSION (before the line is written)   EXPORT (when /logs reads the file)
───────────────────────────────────   ──────────────────────────────────
code → slog → ReplaceAttr hook          /logs → readLogs (bounded tail, last 10)
       (main.go: redactSensitiveAttr)         → sanitizeLogLine (allowlist)
       sensitiveLogKeys → "****"                unknown keys → key=****
                 ↓                             → redactSecrets (literals + regexes)
       stdout + zbot.log                   → Telegram messages
```

### Layer 1 — emission time (`main.go`, `setupLog`)

`setupLog` installs `slog.HandlerOptions{ReplaceAttr: redactSensitiveAttr}`.
Every attribute whose key is in `sensitiveLogKeys` (`token`, `secret`,
`password`, `passwd`, `dsn`, `connection`, `authorization`, `api_key`, `apikey`,
`file`, `filename`, `text`, `payload`, `message`) has its value replaced with
`****` **before** the handler writes the line to stdout and `zbot.log` — at any
group nesting depth (`slog.Group("auth", "token", ...)` is redacted too). So a
secret ideally never reaches the log file at all.

On top of the hook, the source code avoids logging sensitive data in the first
place: message handlers log safe metadata only (`text_len`, `cmd`, `chat_id`,
`chat_type`) instead of raw message text or the full `*tele.Message` struct
(`zbot/zbot.go`, `utils/utils.go`), and the database layer logs the engine
instead of the file path (`repository/sqlite/database.go`).

### Layer 2 — `/logs` export time (`commands/logs.go`)

`readLogs` reads only a bounded tail of `zbot.log` (64 KiB window growing to a 1
MiB hard cap, clamped to the file size) and returns the 10 latest entries. Each
selected entry then goes through:

1. `sanitizeLogLine` — parses the slog TextHandler (logfmt) line and keeps only
   the `safeLogKeys` allowlist (`time`, `level`, `msg`, `err`, `user`,
   `chat_id`, `text_len`, ...); every other key is emitted as `key=****`.
   Non-logfmt lines pass through unchanged.
2. `redactSecrets` — final pass replacing configured literal secrets (bot token,
   DB connection string and its raw path via `logSecrets` in `zbot/zbot.go`)
   plus recognizable credential patterns: Telegram bot tokens (`123456:AAE...`,
   including URL-encoded `%3A`), URL/DSN credentials (`scheme://user:pass@` →
   `scheme://****@`) and bearer tokens (`Bearer ...` → `Bearer ****`).

This catches anything that slipped past layer 1 — for example a token embedded
inside a `msg="..."` value — and controls which fields are exportable at all.

### Tests

- `main_test.go` — layer 1: sensitive keys (also inside `slog.Group`) are `****`
  in `zbot.log`, operational keys (`chat`, `engine`) stay readable.
- `commands/logs_test.go` — layer 2: allowlist redaction, secret/token/URL/
  bearer redaction, tail-reader edge cases, rune-safe truncation.
- `zbot/admin_test.go` — end-to-end: `/logs` sends exactly the 10 latest entries
  as separate messages to the admin's private chat, with zero plaintext secrets
  in any `sendMessage` payload.
