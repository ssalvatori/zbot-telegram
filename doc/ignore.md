# Zbot Ignore Messages Feature

The ignore feature can be enabled or disabled per channel through `Channel.IgnoreEnabled` in [Repository Channel](../repository/channel.go). New channels and channels migrated from older schemas default to enabled.

## Channel Configuration

- If `IgnoreEnabled` is `true`, all ignore features are available for that channel.
- If `IgnoreEnabled` is `false`, ignore enforcement is suspended. Global administrators running `!ignore` get `Ignore Feature disable for this channel`; other users are still rejected. Normal commands continue to work.
- Use `ChannelRepository.SetIgnoreEnabled` to change the setting. Disabling clears all ignore entries for that channel; re-enabling starts with an empty list.

## Message Handling

- Each Telegram group or channel has its own ignore list. Private chats are not supported, and `!ignore` commands are not processed there.
- Ignore enforcement and management require an identifiable Telegram user. Channel posts that Telegram sends without a user sender cannot be matched to an ignore entry or authorized as administrator commands.
- Messages from an actively ignored user are dropped before any bot processing. This includes commands, external modules, learning, and all other handling; no response is sent.
- Configured *zbot global administrators* and bot itself are exempt from ignore lists, including when running ignore-management commands.
- The [SQLite ignore-list repository](../repository/sqlite/ignore_list.go) persists entries across bot restarts. Expired entries stop applying immediately and are omitted from `!ignore list`.
- While the bot is running, a background worker removes expired entries from SQLite every hour.

## Ignored User Identity

- `<username>` is a Telegram username, with an optional leading `@`.
- Usernames are case-insensitive and are normalized to lowercase before storage and comparison.
- Users without a Telegram username cannot be ignored with these commands.
- Invalid usernames return an error and do not modify the ignore list. Adding a username does not perform a Telegram account-existence lookup; deleting a username without an active ignore reports that none was found.
- A channel has at most one active ignore entry per normalized username.

## Duration and Expiry

- Every ignore has a fixed duration of **10 minutes (600 seconds)**.
- A new ignore expires 10 minutes after it is created.
- Adding a user who is already actively ignored in the same channel extends the current expiry by another 10 minutes.
- Adding a user whose previous ignore has expired creates a new 10-minute ignore.
- Expiry and removal apply only to the current channel; they do not affect other channels.

## Commands

All commands are available only in groups/channels and only to *zbot global administrators*. Requests from non-administrators are rejected.

| Command | Description |
| --------- | ------------- |
| `!ignore add <username>` | Add the user to the current channel's ignore list for 10 minutes. If the user is already actively ignored, extend the current expiry by 10 minutes. Confirm the addition or extension in the response. |
| `!ignore list` | List active ignored users for the current channel, including each username and its UTC expiry. If the list is empty, respond that there are no ignored users. |
| `!ignore del <username>` | Remove the user's active ignore from the current channel immediately. If the user is not actively ignored, report that no active ignore was found. Other channels are not affected. |
| `!ignore remove-all` | Clear the ignore list of the current channel. |

## Examples

```text
!ignore add @Alice
!ignore list
!ignore del alice
```

Usernames in these examples refer to the same normalized identity: `@Alice`, `Alice`, and `alice` are equivalent.
