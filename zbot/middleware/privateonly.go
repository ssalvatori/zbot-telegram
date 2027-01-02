package middleware

import (
	"log/slog"

	tele "gopkg.in/telebot.v4"
)

// PrivateOnly restricts a handler to private chats. Messages sent in group
// chats are dropped silently (no response), as required for admin commands
// such as /logs. Updates without a message or chat are dropped (fail closed).
func PrivateOnly() tele.MiddlewareFunc {
	return func(next tele.HandlerFunc) tele.HandlerFunc {
		return func(c tele.Context) error {

			msg := c.Message()
			if msg == nil || msg.Chat == nil {
				slog.Debug("private check: no message or chat in update")
				return nil
			}

			if !msg.Private() {
				slog.Debug("private check: ignoring non-private message", "chat_id", msg.Chat.ID, "chat_type", msg.Chat.Type)
				return nil
			}

			return next(c)
		}
	}
}
