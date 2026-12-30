# Zbot Ignore Messages Feature

## Message Handling

- Each Telegram group or channel has its own ignore list. Private chats are not supported, and `!ignore` commands are not processed there.
- Messages from an actively ignored user are dropped before any bot processing. This includes commands, external modules, learning, and all other handling; no response is sent.
- Configured *zbot global administrators* are exempt from ignore lists, including when running ignore-management commands.
- Ignore enforcement is always enabled. The legacy `zbot.ignore` configuration flag does not disable it.
- Ignore entries are persisted in the database and survive bot restarts. Expired entries stop applying immediately and are omitted from `!ignore list`.

## Ignored User Identity

- `<username>` is a Telegram username, with an optional leading `@`.
- Usernames are case-insensitive and are normalized to lowercase before storage and comparison.
- Users without a Telegram username cannot be ignored with these commands.
- Invalid or unknown usernames return an error and do not modify the ignore list.
- A channel has at most one active ignore entry per normalized username.
- The user's telegram id should also be stored in the db. It should fetched from a given `<username>`.

## Duration and Expiry

- Every ignore has a fixed duration of **10 minutes (600 seconds)**. The legacy `ignore_duration` configuration setting does not change this duration.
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

## Examples

```text
!ignore add @Alice
!ignore list
!ignore del alice
```

Usernames in these examples refer to the same normalized identity: `@Alice`, `Alice`, and `alice` are equivalent.
