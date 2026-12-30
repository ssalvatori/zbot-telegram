# Zbot Ignore Messages Feature

Messages coming from an user in the ignore list should be ignored (not processed), each channel has it own ignore list. Each user should be ignore for standard time of `10 minutes`

## Public Command

Only zbot administrator can add user to the channel's ignore list.

| Command | Description |
| --------- | ------------- |
| `!ignore add <username>` | -> this will ignore the user for 10 minutes |
| `!ignore list` | -> List of ignored user for a given channel |
| `!ignore del <username>` | -> Remove ignored user from the list. |
