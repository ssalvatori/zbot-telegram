# Zbot Defintion Feature

Zbot can learn from messages in the channel and store them in a database. Each definition consists of a  *term* and *meaning* and they are independent of each channel.

## Public Commands

This feature is available to all users in the channel. The following commands can be used to interact with the learn feature, they are channel specific, they don't work in private messages.

| Command | Description |
| --------- | ------------ |
| `!learn <term> <meaning>` | Learn a `<term>` with `<meaning>`; duplicate terms receive a numeric suffix |
| `? <term>` or `!get <term>` | Get a `<term>`'s meaning |
| `!append <term> <meaning>` | Append a `<meaning>` to a `<term>` |
| `!who <term>` | Get information about a `<term>` |
| `!last` | Get the last learned term |
| `!lock <term>` | Lock a `<term>` to prevent modifications |
| `!forget <term>` | Delete a `<term>` from the dictionary |
| `!stats` | Get the total number of terms |
| `!rand <limit>` | Get a random term, with an optional `<limit>` (default 1, max 20) |
| `!top <limit>` | Get the top terms by hits |
| `!search <term>` | Search for similar `<term>` |
| `!find <text>` | Find terms whose meaning contains `<text>` |
| `!forget <term>` | Delete a `<term>` from the dictionary, it can be done only by an admin channels or zbot global admis |
| `!last` | Get the last learned term |

## TODO

!who fails when definitions doesn't exist.
Modify the structure how users are mapped to definitions (so we can name them with @user).

Check if learn is enabled or not for a give channel
