package middleware

import (
	"log/slog"

	tele "gopkg.in/telebot.v4"
)

// RegistryChannel returns a middleware that tracks all chats (on groups and supergroups) the bot is in.
// It should be used to maintain an up-to-date registry of all channels/groups (skip any private messages)
//
// Usage:
//
//	tb.Use(middleware.RegistryChannel(trackFunc))
//
// Where trackFunc is a function that receives a tele.Chat and should
// add it to your channel registry.
func RegistryChannel(trackFunc func(tele.Chat)) tele.MiddlewareFunc {
	return func(next tele.HandlerFunc) tele.HandlerFunc {
		return func(c tele.Context) error {

			// Invitation to channels also comes a message in the middlware, we need to identify only real messages.
			if message := c.Message(); message != nil && message.Chat != nil && message.Text != "" && (message.Chat.Type == "group" || message.Chat.Type == "supergroup") {
				slog.Debug("registry middleware: tracking chat from context", "chat_id", message.Chat.ID, "chat_title", message.Chat.Title)
				trackFunc(*message.Chat)
			}

			return next(c)
		}
	}
}
