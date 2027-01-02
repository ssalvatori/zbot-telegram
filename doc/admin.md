# Zbot Administration

List of commands available for zbot administrator.

| Command    | Scope (Private, Chat) | Description                                               |
| ---------- | --------------------- | --------------------------------------------------------- |
| `/logs`    | Private               | Show last 10 log entries (secret information is redacted) |
| `/ping`    | Private               | Check if the bot is running                               |
| `/version` | Private               | Show the bot version, git hash and build time             |

## Show logs command

This feature allows the zbot administrator to check the latest zbot logs without the
need to access where the bot runs. The command `/logs` is only available to the
zbot administrator, it should return the last 10 log entries. Each log entry
should be sent in a separate message (for readability purposes).

This command only works in private chat with the bot, if the command is sent in
a group chat it should be ignored without any response.

Any secret information will be redacted using `****`.
