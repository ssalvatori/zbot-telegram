# command_definition — Analysis & Recommendations

Review of the 12 command definitions (`append`, `find`, `forget`, `get`, `last`,
`learn`, `lock`, `rand`, `search`, `stats`, `top`, `who`) and their tests.
Ordered by priority: bugs and user-facing behavior first, refactors next, cosmetic
cleanup last.

## 1. ~~Bug: duplicate entry in `DefinitionCommandList`~~ ✅ Done

`commands/commands.go` listed `"last"` twice in `DefinitionCommandList`; the duplicate was removed.

## 2. Open TODO: admin-only `!forget`

`forget.go:36` has `// TODO: restrict !forget so it can only be triggered by bot
administrators.` — the help text already promises this restriction, so it should be
implemented (e.g. check `user` against an admin list before calling `Db.Forget`).

## 3. Inconsistent error handling (high priority)

Each command handles DB errors differently. Standardize on `command.ErrInternalError`
for unexpected DB failures.

**Decided:** internal errors are never shown to users. `CommandsList.Run`
(`commands/commands.go`) now replies `"Error, try again later"` for any error other
than `ErrNextCommand` / `ErrLearnDisabledChannel` (previously "Internal Error, check
logs"). The admin path (`zbot/admin.go`) already only logs errors and sends nothing.

- `learn.go:50` — returns the raw `err` from `Db.Set` instead of `command.ErrInternalError`.
- `last.go:46` — returns the raw `err` from `Db.Last`.
- `lock.go:48` — returns the raw `err` from `Db.Lock`.
- `rand.go:66`, `top.go:70`, `search.go:50` — return `fmt.Errorf("internal error, check logs")`,
  a different sentinel than `command.ErrInternalError`; tests compare strings instead of using `errors.Is`.
- `stats.go:42` — returns `repository.ErrInternalError` (different sentinel from the `command` package).
- `who.go:54` — returns `fmt.Errorf("definition [%s] not found", ...)` for not-found, while
  `get.go`/`forget.go` return a friendly user-facing string with `nil` error. Pick one convention.

## 4. Test quality issues

- **Possible test/code mismatch**: `find_test.go:27-28` expects `""` when the mock
  returns `NotFound`, but `find.go:45` returns a "wasn't found" message string on
  `ErrNotFound`. Verify the mock behavior and align the assertion with the code.
- **Shared mutable package-level commands** (`appendCommand`, `findCommand`, …) are
  mutated inside each test (`cmd.Db = ...`). Tests are not parallel-safe and order-
  dependent. Prefer constructing a fresh command inside each test.
- **Misleading test comments**: `rand_test.go:33` and `top_test.go:57` say "capped at
  100" but the code caps at `randMax = 20` / `topMax = 20`. Fix the comments.
- Several "private message" assertions only check `assert.Error` without verifying
  the error is `command.ErrNextCommand` (e.g. `last_test.go:50-51`,
  `stats_test.go:41-42`, `lock_test.go:40-41`). Use `assert.Equal(t, command.ErrNextCommand, err)`.

## 5. Regex compiled on every call (performance)

Every `ProcessText` calls `regexp.MustCompile(...)` inside the method body, so the
pattern is recompiled for every incoming message. Hoist them to package-level
`var` (like `findLimit` already is), e.g. `var appendPattern = regexp.MustCompile(...)`.

## 6. Regex pattern inconsistencies

- `get.go` uses `^\?` (question-mark trigger) while all others use `!`.
- `forget.go`, `lock.go`, `who.go` anchor with `$`; the others don't, so trailing
  whitespace is handled inconsistently across commands.
- `find.go` / `search.go` accept an empty argument (`(\S*)` after `\s`), which then
  queries the DB with an empty string; consider requiring at least one character.

## 7. Duplicated guard logic

Every command repeats the same two blocks:

```go
if private { return "", command.ErrNextCommand }
...
if command.CheckLearnCommandOnChannel(channelName) { return "", command.ErrLearnDisabledChannel }
```

Extract a helper such as `func allowed(channelName string, private bool) error` in this
package and call it from all commands.

## 8. Unused `HelpMessage` struct field

`AppendCommand`, `FindCommand`, `ForgetCommand`, `GetCommand`, `LockCommand`,
`RandCommand`, `SearchCommand`, `StatsCommand`, and `WhoCommand` all declare a
`HelpMessage string` field that is never read — `ShowHelp` always returns the
package-level constant. Either remove the field or make `ShowHelp` return it.

## 9. Inconsistent `SetDb` implementations

Only `LastCommand`, `TopCommand`, and `WhoCommand` implement `SetDb`.
`LastCommand.SetDb` (last.go:28) is a no-op — it does not assign `handler.Db`, unlike
`TopCommand.SetDb` and `WhoCommand.SetDb`. Either add `SetDb` to every command that
holds a `Db`, or drop it and rely on struct initialization.

## 10. Magic-number variable naming

- `find.go:22` — `var findLimit = 10`
- `search.go:24` — `var findSearch = 10` (misnamed; should be `searchLimit`)
- `last.go:25` — `const defaultLastItems = 10`

Rename to a consistent `…Limit` convention and consider making them `const`.

## 11. Minor: `get.go` case handling

`get.go:43` lowercases the term for the DB lookup but `get.go:46` echoes the original
casing in the "Not found!" message. Decide whether to normalize the displayed term too.

## 12. Dead code & comments to clean up

- `get.go:58` — commented-out `// }`.
- `stats.go:47` — commented-out `// return "", result`.
- `who.go:64-66` — commented-out error-handling block.
- `learn.go:35,44` — commented-out date logic.
- Import grouping is inconsistent (`log/slog` on its own line in several files); run `gofmt`/`goimports`.
