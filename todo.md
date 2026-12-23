# Best-Practices Recommendations & Action Plan

This document captures actionable recommendations for `zbot-telegram` based on Go idioms, Telegram bot development best practices, security, reliability, testing, CI/CD, and containerization.

---

## P0 — Critical Bugs & Security

### Correctness & Runtime Bugs
- [ ] `P0-03` **Fix duplicate handler registration and duplicated command list in `registerAdminCommands`** ([`zbot/admin.go`](./zbot/admin.go)): `tb.Handle(...)` and `adminCommands = append(...)` run inside the `for _, admin := range b.admins` loop. With multiple admins, handlers are overwritten repeatedly and each subsequent admin gets duplicate entries in their Telegram command menu. Register `tb.Handle` once outside the loop and build `adminCommands` once before applying `tb.SetCommands` per admin scope.
- [ ] `P0-04` **Add `repository.UserIgnore` to `AutoMigrate`** ([`repository/sqlite/database.go`](./repository/sqlite/database.go)): `Init()` migrates `&repository.Definition{}` and `&repository.Channel{}` but omits `&repository.UserIgnore{}`, even though `UserIgnoreList`, `UserCheckIgnore`, `UserIgnoreInsert`, and `UserCleanupIgnorelist` query it.
- [ ] `P0-08` **Guard against `nil` `Sender` / `ReplyTo.Sender`** ([`zbot/zbot.go`](./zbot/zbot.go), [`repository/user.go`](./repository/user.go)): `messagesProcessing`, `cmdProcessing`, `handleExternalModule`, and `repository.NewUser` dereference `message.Sender` and `msg.ReplyTo.Sender` without nil checks, which can panic on channel posts, anonymous group admins, or system messages.
- [ ] `P0-09` **Check all ignored error return values** ([`zbot/zbot.go`](./zbot/zbot.go)): Handle and propagate errors from `b.EnableOrAddChannel`, `b.db.AddChannel`, `b.db.EnableChannel`, `b.db.TrackChannel`, and `command.LookPathCommand` in `runExternalModule` (flagged by `errcheck` in `golangci-lint`).
- [ ] `P0-10` **Close the log file handle on shutdown and tighten permissions** ([`main.go`](./main.go)): `setupLog` opens `zbot.log` with `os.OpenFile(..., 0o644)` and leaks the `*os.File` without closing it on exit. Return a cleanup function (e.g., `func() error`) and `defer` it in `run`. Use `0o600` permissions (logs should not be world-readable), prefer `os.O_APPEND` over `os.O_TRUNC` so logs survive restarts, and consider log rotation.
- [ ] `P0-16` **Add panic recovery middleware and structured `OnError` handler** ([`zbot/zbot.go`](./zbot/zbot.go)): `tele.NewBot` does not set `Settings.OnError` and does not register `middleware.Recover()`. Any panic inside a command or middleware will crash the entire bot process, and handler errors bypass `slog`.

### Security
- [ ] `P0-11` **Redact secrets before returning `!logs` output** ([`commands/logs.go`](./commands/logs.go)): `readLogs` can leak sensitive values (Telegram bot token, DB credentials, connection strings) into chat. Implement secret redaction/masking and avoid logging raw tokens or full message structs containing secrets.
- [ ] `P0-12` **Bound memory when reading `zbot.log` and fix UTF-8 truncation** ([`commands/logs.go`](./commands/logs.go)): `os.ReadFile` loads the entire log file into memory on every `!logs` call. Read only the tail (e.g., seek from end of file or cap bytes read). In `truncateMessage`, truncate on rune/UTF-8 boundaries instead of raw byte indices (`msg[len(msg)-maxLength:]`) to avoid invalid UTF-8 strings.
- [ ] `P0-13` **Harden external module execution** ([`commands/external.go`](./commands/external.go), [`zbot/zbot.go`](./zbot/zbot.go), [`utils/utils.go`](./utils/utils.go)):
  - Use `exec.CommandContext` with a strict timeout so hung external scripts cannot block handler goroutines indefinitely.
  - Use `filepath.Join` and verify the resolved path stays inside `PathModules` (prevent path traversal via `..` or symlinks).
  - Validate module names against the configured allowlist rather than accepting arbitrary user-supplied filenames.
  - Bound stdout/stderr output size (e.g., `io.LimitReader`) to prevent OOM from noisy or malicious scripts.
  - Sanitize `cmd.Env` (strip secrets such as `ZBOT_TOKEN` or pass a minimal allowlisted environment) so child processes cannot exfiltrate bot credentials.
- [ ] `P0-14` **Keep secrets out of config files tracked in Git** ([`zbot.conf`](./zbot.conf), [`zbot/configuration.go`](./zbot/configuration.go)): Provide a `zbot.conf.example` template, add `zbot.conf` to `.gitignore`, and support overriding `token` and DB credentials via environment variables (e.g., `ZBOT_TOKEN`).
- [ ] `P0-17` **Enforce private-chat-only execution for admin commands** ([`zbot/admin.go`](./zbot/admin.go), [`zbot/middleware/isadmin.go`](./zbot/middleware/isadmin.go)): `registerAdminCommands` sets Telegram's command menu to `CommandScopeChat` (UI hint only), but `tb.Handle` only attaches `AdminOnly` without checking `c.Message().Private()`. An admin invoking `/logs` in a group chat would leak bot logs to every group member. Add a `PrivateOnly` middleware on sensitive admin commands.
- [ ] `P0-18` **Remove raw update/message logging to protect user privacy** ([`zbot/zbot.go`](./zbot/zbot.go)): `tb.Use(middleware.Logger())` logs raw Telegram updates via stdlib `log` (bypassing `slog` and dumping message content/PII), and `messagesProcessing` logs the entire `message` struct (`"chat", message, "text", message.Text`). Replace with a custom `slog` middleware that logs only safe metadata (`update_id`, `chat_id`, `user_id`, command name, latency).
- [ ] `P0-19` **Validate and bound user-supplied definition inputs** ([`commands/definition/learn.go`](./commands/definition/learn.go), [`commands/definition/append.go`](./commands/definition/append.go)): Enforce maximum lengths on `Term` and `Meaning` to prevent database bloat and message-size abuse from group members.

---

## P1 — Architecture, Interfaces & Concurrency

### Repository & Database Layer
- [ ] `P1-01` **Propagate `context.Context` through repository interfaces and queries** ([`repository/database.go`](./repository/database.go), [`repository/channel.go`](./repository/channel.go), [`repository/sqlite/database.go`](./repository/sqlite/database.go)): Pass `ctx context.Context` as the first parameter on all DB methods and use `d.DB.WithContext(ctx)` for cancellation and timeouts.
- [ ] `P1-04` **Eliminate duplicated channel methods in `repository/sqlite`** ([`repository/sqlite/database.go`](./repository/sqlite/database.go), [`repository/sqlite/channel.go`](./repository/sqlite/channel.go)): All 7 channel methods are copy-pasted on both `Database` and `ChannelRepository`, and `TrackChannel` allocates a throwaway `NewChannelRepository(d.DB)` per call. Embed `*ChannelRepository` in `Database` (or delegate cleanly) so the logic lives in one place.
- [ ] `P1-05` **Fix or remove the broken `repository.New` factory** ([`repository/factory.go`](./repository/factory.go), [`main.go`](./main.go)): `repository.New` currently returns an error telling callers to call `sqlite.NewDatabase` directly, while `main.go` duplicates the engine switch. Either make `repository.New` functional (e.g., via registration or moving construction to a dedicated wiring layer) or delete the dead factory.
- [ ] `P1-07` **Fix check-then-act (TOCTOU) races in DB writes** ([`repository/sqlite/channel.go`](./repository/sqlite/channel.go), [`repository/sqlite/database.go`](./repository/sqlite/database.go), [`zbot/zbot.go`](./zbot/zbot.go)):
  - Use GORM `clause.OnConflict` upsert in `TrackChannel` and `EnableOrAddChannel` instead of `CheckIfChannelExist` followed by `Create`/`Updates`.
  - Wrap `Append` and `Lock` in atomic conditional updates (`WHERE locked = false`) or transactions to avoid lost updates under concurrency.
- [ ] `P1-08` **Make `Close() error` satisfy `io.Closer`** ([`repository/database.go`](./repository/database.go), [`repository/sqlite/database.go`](./repository/sqlite/database.go)): Return errors from `Close()` instead of only logging them.

### Bot & Command Architecture
- [ ] `P1-09` **Replace `container/list` with a typed slice in `CommandsList`** ([`commands/commands.go`](./commands/commands.go)): `container/list` uses untyped `any` values and requires type assertions (`cmd.(zbotCommand)`, `e.Value.(*CommandElement)`) that can panic at runtime. Use `[]CommandElement` and accept `zbotCommand` directly in `Chain`.
- [ ] `P1-10` **Remove mutable package-level globals in `commands`** ([`commands/commands.go`](./commands/commands.go), [`commands/external.go`](./commands/external.go)): Move `DisabledCommands`, `DisableLearnChannels`, `ExecCommand`, and `LookPathCommand` into struct fields/dependencies injected via constructors to improve testability and eliminate data races. Also deduplicate `"last"` in `DefinitionCommandList` (currently listed twice).
- [ ] `P1-11` **Use `b.cfg.LogFileName` consistently in `LogsCommand`** ([`zbot/zbot.go`](./zbot/zbot.go), [`main.go`](./main.go)): `buildAdminCommands` hardcodes `command.DefaultLogsPath` instead of using `b.cfg.LogFileName`, making the config field ineffective.
- [ ] `P1-12` **Validate configuration on load** ([`zbot/configuration.go`](./zbot/configuration.go), [`zbot/zbot.go`](./zbot/zbot.go)): Fail fast on missing `Token`, invalid `Db.Engine` / empty `Db.File`, and normalize `IgnoreDuration <= 0` during `LoadConfig` (resolving the existing `TODO` comments).
- [ ] `P1-13` **Resolve `IsAdmin` inconsistency** ([`zbot/admin.go`](./zbot/admin.go)): `IsAdmin` checks `b.cfg.Admins` while `b.admins` stores verified admins (noted in the existing `TODO`). Decide on one source of truth and document it clearly.
- [ ] `P1-14` **Remove `mapstructure` reflection for identical structs** ([`zbot/zbot.go`](./zbot/zbot.go), [`utils/utils.go`](./utils/utils.go)): Converting `[]ConfigurationModule` to `[]ExternalModule` and looking up `GetCommandFile` can be done with a simple typed loop/map instead of `mapstructure.Decode` on `any`, allowing removal of the `github.com/go-viper/mapstructure/v2` dependency.
- [ ] `P1-15` **Add a bounded graceful-shutdown timeout** ([`zbot/zbot.go`](./zbot/zbot.go), [`main.go`](./main.go)): `Run` blocks indefinitely on `<-done` after `tb.Stop()`. Bound shutdown with a timeout context and cancel in-flight command/DB contexts so a stuck handler or external command cannot hang `SIGTERM`.

### Telegram Bot Best Practices
- [ ] `P1-16` **Declare explicit `AllowedUpdates` on `tele.LongPoller`** ([`zbot/zbot.go`](./zbot/zbot.go)): Restrict `LongPoller.AllowedUpdates` to the update types the bot actually handles (e.g., `[]string{"message", "my_chat_member"}`) to reduce bandwidth, noise, and attack surface. Consider a startup policy for stale/queued updates after downtime so the bot does not replay old commands into groups.
- [ ] `P1-17` **Handle Telegram's 4096-character message limit globally** ([`zbot/zbot.go`](./zbot/zbot.go), [`commands/logs.go`](./commands/logs.go)): Only `LogsCommand` truncates output; all other commands (`!get`, `!find`, `!search`, `!help`, external modules) call `c.Send(response)` directly, which fails with `400 Bad Request: message is too long` when responses exceed 4096 characters. Add a centralized send helper that splits or safely truncates on rune/UTF-16 boundaries.
- [ ] `P1-18` **Unify group join/leave authorization on `OnMyChatMember`** ([`zbot/zbot.go`](./zbot/zbot.go)): Telegram recommends `my_chat_member` updates over legacy `new_chat_members` (`OnAddedToGroup`), as service messages can be omitted in large supergroups. Handle both unauthorized joins (`left`/`kicked` → `member`/`administrator`) and removals (`kicked`/`left`) in `handleMyChatMember`.
- [ ] `P1-19` **Add rate limiting, flood control (HTTP 429), and channel-tracking cache** ([`zbot/zbot.go`](./zbot/zbot.go), [`zbot/middleware/registrychannel.go`](./zbot/middleware/registrychannel.go), [`zbot/admin.go`](./zbot/admin.go)):
  - `RegistryChannel` writes to SQLite on every single group message; cache known `(chat_id -> title)` in memory and only write on new chats or title changes.
  - Add per-user / per-chat rate limiting on commands (especially DB searches and external modules) to prevent spam/DoS and Telegram flood limits (`429 Too Many Requests`).
  - Handle Telegram `tele.FloodError` (`RetryAfter`) with backoff in `NotifyAdmins` and bulk sends.
- [ ] `P1-20` **Remove placeholder `"spam"` substring filter in `filterUpdate`** ([`zbot/zbot.go`](./zbot/zbot.go)): `strings.Contains(u.Message.Text, "spam")` silently drops legitimate messages containing the word `"spam"` (e.g., `!learn spam ...`). Remove it or replace it with configurable rate-limiting / anti-abuse middleware.
- [ ] `P1-21` **Define a consistent `ParseMode`, escaping, and link-preview policy** ([`zbot/zbot.go`](./zbot/zbot.go)): Explicitly configure `ParseMode` (plain text by default, or HTML with `html.EscapeString` on all user-controlled content to prevent formatting injection) and pass `tele.NoPreview` for definition/log replies so learned URLs do not trigger unwanted link previews.
- [ ] `P1-22` **Fix `cleanUpCommands` scope cleanup** ([`zbot/zbot.go`](./zbot/zbot.go), [`zbot/admin.go`](./zbot/admin.go)): `tb.DeleteCommands()` only clears the default scope, leaving stale per-admin `CommandScopeChat` menus intact when admin commands change or an admin is removed. Delete commands per admin scope as well.
- [ ] `P1-23` **Consider optional Webhook mode with Secret Token verification** ([`zbot/zbot.go`](./zbot/zbot.go), [`zbot/configuration.go`](./zbot/configuration.go)): For production deployments, support `tele.Webhook` (TLS + `SecretToken` / `X-Telegram-Bot-Api-Secret-Token` validation) alongside `LongPoller`.

---

## P2 — Go Idioms, Performance & Code Quality

### Package & Naming Conventions
- [ ] `P2-01` **Align package names with directory names** ([`commands/commands.go`](./commands/commands.go), [`commands/definition/learn.go`](./commands/definition/learn.go)):
  - Rename `package command` in `commands/` to `package commands` (eliminates import aliasing everywhere).
  - Rename `package command_definition` in `commands/definition/` to `package definition` (Go discourages underscores in package names and package names should match their directory).
- [ ] `P2-02` **Break up the `utils` catch-all package** ([`utils/utils.go`](./utils/utils.go)): Move `ParseCommand`, `GetCommandFile`, and `RunExternalCommand` to the `commands` or `zbot` package where they belong, and remove unused/trivial helpers (`ConvertToDateToUTC`, `StringToArray`, `GetCurrentDirectory` if superseded by `filepath.Abs`).

### Performance
- [ ] `P2-03` **Precompile all regular expressions at package level** ([`commands/commands.go`](./commands/commands.go), [`commands/external.go`](./commands/external.go), [`commands/logs.go`](./commands/logs.go), [`commands/definition/`](./commands/definition), [`utils/utils.go`](./utils/utils.go)): Every command's `ProcessText` (all 12 files in `commands/definition/`, plus `GetCommandName`, `ExternalCommand`, `LogsCommand`, `ParseCommand`) calls `regexp.MustCompile` on every incoming message and runs both `MatchString` and `FindStringSubmatch`. Move all regexes to package-level `var` declarations and call `FindStringSubmatch` once (checking `if matches := re.FindStringSubmatch(text); matches != nil`).
- [ ] `P2-08` **Use `strings.Builder` instead of `+=` in loops** ([`zbot/admin.go`](./zbot/admin.go)): Build the `/help` response with `strings.Builder` instead of repeated string concatenation inside the command loop.

### Error Handling & Logging
- [ ] `P2-09` **Lowercase `ErrLearnDisabledChannel` error string** ([`commands/commands.go`](./commands/commands.go)): Change `"Definitions commands disabled for this channel"` to lowercase per Go `ST1005`.
- [ ] `P2-07` **Fix `golangci-lint` findings** ([`main.go`](./main.go), [`zbot/zbot.go`](./zbot/zbot.go), [`repository/sqlite/database.go`](./repository/sqlite/database.go), [`repository/mock.go`](./repository/mock.go), [`commands/commands_test.go`](./commands/commands_test.go)):
  - Convert `if/else if` chain on `conf.Db.Engine` in `main.go` to a `switch` (`QF1003`).
  - Remove unused functions/dead code (`registerExternalModules`, `handleExternalModule`, `handleAdminText` if not wired yet; `ZbotDatabaseMock._set`; `assertCommandError` and `disableLearn` in `commands_test.go`; unused `HelpMessage` field on `ForgetCommand`).
  - Avoid computing `buildTime = time.Now().Format(...)` at package init in [`zbot/zbot.go`](./zbot/zbot.go) (use a constant `"unknown"` default overridden by `-ldflags`).

---

## P3 — Testing, CI/CD, Docker & Repository Hygiene

### Testing
- [ ] `P3-01` **Add unit tests for `repository/sqlite`** ([`repository/sqlite/`](./repository/sqlite)): Expand tests using in-memory SQLite (`:memory:`) covering `Init`/migrations, CRUD for definitions (`Set` collision retries, `Get` case-insensitivity, `Append` + lock enforcement, `Lock`, `Forget`, `Find`, `Search`, `Top`, `Last`, `Rand`, `Statistics`, `IncreaseHits`), remaining channel methods (`AddChannel`, `EnableChannel`, `DisableChannel`, `ListChannels`, `RemoveChannel`), and `UserIgnore`.
- [ ] `P3-02` **Add tests for `zbot/admin.go` multi-admin registration** ([`zbot/admin_test.go`](./zbot/admin_test.go)): Cover multiple admins to prevent regression of duplicate command registration.
- [ ] `P3-03` **Add nil-safety tests for Telegram update edge cases** ([`zbot/zbot_test.go`](./zbot/zbot_test.go), [`user/user_test.go`](./user/user_test.go)): Test updates with `Sender == nil`, `Chat == nil`, and `ReplyTo.Sender == nil`.

### CI/CD & Tooling
- [ ] `P3-04` **Add linting, formatting, and vulnerability scanning to GitHub Actions** ([`.github/workflows/ci.yml`](./.github/workflows/ci.yml)):
  - Add `gofmt` check, `go vet ./...`, `golangci-lint` (via `golangci/golangci-lint-action`), and `govulncheck ./...` steps to match `Makefile` targets (`lint`, `verify`, `security`).
  - Add explicit least-privilege `permissions: { contents: read }` to the workflow.
  - Ensure `codecov/test-results-action` receives a generated JUnit XML file (e.g., via `gotestsum --junitfile`).
- [ ] `P3-05` **Add a `.golangci.yml` configuration file**: Pin enabled linters (`errcheck`, `govet`, `staticcheck`, `unused`, `ineffassign`, `gocritic`, `misspell`, `errorlint`, `gosec`, `bodyclose`) so local `make verify` and CI enforce identical standards.
- [ ] `P3-06` **Stabilize dependencies in `go.mod`** ([`go.mod`](./go.mod)): Remove the commented-out `gopkg.in/telebot.v4` line and upgrade from `v4.0.0-beta.10` to a stable release when available.

### Docker & Releases
- [ ] `P3-07` **Harden and optimize [`Dockerfile`](./Dockerfile)**:
  - Run the final container as a non-root user (`USER`).
  - Copy `go.mod` and `go.sum` and run `go mod download` before `COPY . .` to preserve Docker layer caching.
  - Add `--no-install-recommends` to `apt-get install` and clean `/var/lib/apt/lists/*` in the build stage too.
  - Add a `.dockerignore` file excluding `.git`, `*.db`, `*.log`, `coverage.out`, `zbot.conf`, `db-old/`, `.idea/`, `.vscode/`, and `graft/`.
  - Note: `Makefile` passes `--build-arg OS=linux --build-arg ARCH=amd64`, whereas `Dockerfile` uses BuildKit's `TARGETOS`/`TARGETARCH` — align `Makefile` and `Dockerfile` build args.

### Repository Hygiene
- [ ] `P3-08` **Remove legacy `db-old/` directory** ([`db-old/`](./db-old)): `db-old/` contains 9 dead Go files that are still compiled and tested by `go test ./...` and flagged by `golangci-lint`. Delete it now that `repository/` has replaced it.
- [ ] `P3-09` **Update [`.gitignore`](./.gitignore)**: Add `.idea/`, SQLite WAL sidecar files (`*.db-wal`, `*.db-shm`), `*.diff` (currently untracked in `git status`), and `zbot.conf` (once replaced by `zbot.conf.example`).
- [ ] `P3-10` **Clean up leftover commented-out code**: Remove dead commented blocks in [`zbot/zbot.go`](./zbot/zbot.go), [`zbot/admin.go`](./zbot/admin.go), [`commands/commands.go`](./commands/commands.go), [`commands/definition/learn.go`](./commands/definition/learn.go), and [`go.mod`](./go.mod).
