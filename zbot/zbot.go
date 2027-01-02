// Package zbot wires configuration, Telegram updates, and command processing.
package zbot

import (
	"container/list"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"github.com/go-viper/mapstructure/v2"
	command "github.com/ssalvatori/zbot-telegram/commands"
	commandDefinition "github.com/ssalvatori/zbot-telegram/commands/definition"
	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/ssalvatori/zbot-telegram/utils"
	zbotMiddleware "github.com/ssalvatori/zbot-telegram/zbot/middleware"

	tele "gopkg.in/telebot.v4"
	"gopkg.in/telebot.v4/middleware"
)

// ExternalModule definition
type ExternalModule struct {
	Key         string
	File        string
	Description string
}

// Config is everything the bot needs to run. Build it with ConfigFromFile or
// fill it directly in tests.
type Config struct {
	// Token Telegram API Token (key:secret Format)
	Token string
	// ModulesPath Absolute path where the modules are located
	ModulesPath string
	// Modules list of extra modules
	Modules []ExternalModule
	// Channels pre-configured channels (the list grows as messages arrive)
	Channels []repository.Channel
	// List of global admins.
	Admins []int64
	// LogFileName is the name of the file where logs are written in addition to stdout.
	LogFileName string
}

// Version information, injected at build time with -ldflags -X
var (
	version   = "dev-master"
	buildTime = time.Now().Format("2006-01-02 15:04:05")
	gitHash   = "undefined"
)

const ignoreFeatureDisabledMessage = "Ignore Feature disable for this channel"

// commandPrefix matches messages that should be processed as bot commands (starting with ! or ?)
var commandPrefix = regexp.MustCompile(`^[!?]`)

// teleNewBot creates the telebot instance; it is a var so tests can stub it
// and run the bot without real network access.
var teleNewBot = tele.NewBot

// LoadConfig maps the on-disk configuration into a Config.
func LoadConfig(conf *Configuration) (Config, error) {
	cfg := Config{
		Token:       conf.Zbot.Token,
		ModulesPath: conf.Modules.Path,
		Admins:      conf.Zbot.Admins,
	}

	if err := mapstructure.Decode(conf.Modules.List, &cfg.Modules); err != nil {
		return Config{}, fmt.Errorf("decode modules: %w", err)
	}

	return cfg, nil
}

// Bot is a running zbot instance.
type Bot struct {
	cfg                  Config                          // Configuration, loaded from file or built in tests
	db                   repository.ZbotDatabase         // Database connection, initialized in Run
	channelRepository    repository.ChannelRepository    // Repository for managing channels
	definitionRepository repository.DefinitionRepository // Repository for managing learned definitions
	commands             *command.CommandsList           // List of commands the bot can run, including built-in and learned commands (chained list)
	adminCmds            []command.CommandElement        // List of commands the bot can run for admins
	admins               []Admin                         // List of bot administrators, loaded from configuration and verified at startup
	botUser              *tele.User                      // Bot's own Telegram identity, populated from tb.Me in Run
}

// trackChannel is a helper method for the RegistryChannel middleware
func (b *Bot) trackChannel(chat tele.Chat) {
	_ = b.db.TrackChannel(chat.ID, chat.Title)
}

// New wires a Bot together. It does not touch the network or the database;
// that happens in Run.
func New(cfg Config, database repository.ZbotDatabase) (*Bot, error) {
	if database == nil {
		return nil, errors.New("database not configured")
	}
	if cfg.ModulesPath == "" {
		cfg.ModulesPath = utils.GetCurrentDirectory() + "/../modules/"
	}

	// The command package still keeps these as globals; this is the only place we set them.
	command.Setup()

	b := &Bot{
		cfg:                  cfg,
		db:                   database,
		channelRepository:    database, // Database implements ChannelRepository
		definitionRepository: database, // Database implements DefinitionRepository
	}

	b.commands = b.buildBaseCommands()
	b.commands.List.PushBackList(b.buildLearnCommands().List)

	b.adminCmds = b.buildAdminCommands()

	return b, nil
}

// buildLearnCommand creates the chain of learn commands once.
func (b *Bot) buildLearnCommands() *command.CommandsList {
	d := b.definitionRepository

	cl := &command.CommandsList{List: list.New()}
	cl.Chain("last", &commandDefinition.LastCommand{Db: d})
	cl.Chain("rand", &commandDefinition.RandCommand{Db: d})
	cl.Chain("who", &commandDefinition.WhoCommand{Db: d})
	cl.Chain("find", &commandDefinition.FindCommand{Db: d})
	cl.Chain("get", &commandDefinition.GetCommand{Db: d})
	cl.Chain("search", &commandDefinition.SearchCommand{Db: d})
	cl.Chain("stats", &commandDefinition.StatsCommand{Db: d})
	cl.Chain("top", &commandDefinition.TopCommand{Db: d})
	cl.Chain("learn", &commandDefinition.LearnCommand{Db: d})
	cl.Chain("append", &commandDefinition.AppendCommand{Db: d})
	cl.Chain("forget", &commandDefinition.ForgetCommand{Db: d, IsAdmin: b.IsAdmin})
	cl.Chain("lock", &commandDefinition.LockCommand{Db: d, IsAdmin: b.IsAdmin})

	return cl
}

// buildCommands creates the chain of built-in commands once.
func (b *Bot) buildBaseCommands() *command.CommandsList {
	cl := &command.CommandsList{List: list.New()}
	cl.Chain("help", &command.HelpCommand{Commands: cl})
	cl.Chain("ping", &command.PingCommand{})
	cl.Chain("version", &command.VersionCommand{GitHash: gitHash, Version: version, BuildTime: buildTime})
	cl.Chain("ignore", &command.IgnoreCommand{Db: b.db, IsAdmin: b.IsAdmin, IsExempt: b.isExemptFromIgnore})
	return cl
}

// logSecrets builds the list of secret values that /logs must redact (****):
// the bot token plus the DB connection string, including the raw value behind
// formatted connection strings (e.g. the bare "/path/file.db" inside
// "DB: /path/file.db").
func logSecrets(token, connInfo string) []string {
	secrets := []string{token, connInfo}
	if raw := strings.TrimPrefix(connInfo, "DB: "); raw != connInfo {
		secrets = append(secrets, raw)
	}
	return secrets
}

// buildAdminCommands list of commands that can be run by admins in private chat with the bot.
func (b *Bot) buildAdminCommands() []command.CommandElement {
	// Secrets that must be redacted (****) before log entries are sent back
	// by the /logs command.
	secrets := logSecrets(b.cfg.Token, b.db.GetConnectionInfo())
	logPath := b.cfg.LogFileName
	if logPath == "" {
		logPath = command.DefaultLogsPath
	}
	cmds := []command.CommandElement{
		*command.NewCommandElement("/version", &command.VersionCommand{GitHash: gitHash, Version: version, BuildTime: buildTime}),
		*command.NewCommandElement("/ping", &command.PingCommand{}),
		*command.NewCommandElement("/logs", &command.LogsCommand{Path: logPath, Secrets: secrets}),
	}
	return cmds
}

// Run connects to Telegram and the database and processes updates until ctx
// is cancelled or a fatal error occurs.
func (b *Bot) Run(ctx context.Context) error {
	slog.Info("Loading zbot-telegram", "version", version, "buildTime", buildTime, "gitHash", gitHash)
	slog.Info("Database", "engine", b.db.Engine())
	slog.Info("Modules", "path", b.cfg.ModulesPath)

	poller := &tele.LongPoller{Timeout: 10 * time.Second}

	tb, err := teleNewBot(tele.Settings{
		Token:  b.cfg.Token,
		Poller: tele.NewMiddlewarePoller(poller, b.filterUpdate),
	})
	if err != nil {
		return fmt.Errorf("bot init: %w", err)
	}
	b.botUser = tb.Me
	tb.Use(middleware.Logger())
	tb.Use(zbotMiddleware.RegistryChannel(b.trackChannel))

	if err := b.db.Init(); err != nil {
		return fmt.Errorf("db init: %w", err)
	}
	defer b.db.Close()

	b.admins = b.setupAdministrators(tb)

	b.cleanUpCommands(tb)
	b.registerAdminCommands(tb)

	// b.registerExternalModules(tb)
	tb.Handle(tele.OnText, b.handleText)
	tb.Handle(tele.OnAddedToGroup, b.handleAddedToGroup)
	tb.Handle(tele.OnMyChatMember, b.handleMyChatMember)

	// adminGroup := tb.Group()
	// adminGroup.Use(zbotMiddleware.AdminOnly(b.IsAdmin))

	done := make(chan struct{})
	go func() {
		defer close(done)
		tb.Start()
	}()

	cleanupDone := make(chan struct{})
	go func() {
		defer close(cleanupDone)
		b.runIgnoreCleanup(ctx)
	}()

	<-ctx.Done()
	slog.Info("Shutting down")
	tb.Stop()
	<-done
	<-cleanupDone
	return nil
}

func (b *Bot) runIgnoreCleanup(ctx context.Context) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if ctx.Err() != nil {
				return
			}
			if err := b.db.CleanupIgnoreList(); err != nil {
				slog.Error("clean up expired ignore entries", "err", err)
			}
		}
	}
}

// cleanUpCommands removes all commands from the bot, so that we can set them again with the current configuration.
func (b *Bot) cleanUpCommands(tb *tele.Bot) {
	slog.Debug("Cleaning up commands for all admins", "admin_ids", b.cfg.Admins)

	if err := tb.DeleteCommands(); err != nil {
		slog.Error("delete commands error", "err", err)
	}

}

// registerExternalModules installs a /<key> handler for every configured module whose binary exists.
func (b *Bot) registerExternalModules(tb *tele.Bot) {
	slog.Debug("Modules to load", "modules", b.cfg.Modules)
	botCommands := []tele.Command{}

	for _, module := range b.cfg.Modules {
		cmdString := "/" + module.Key
		slog.Debug("Loading module", "key", module.Key, "path", b.cfg.ModulesPath+module.File)

		if _, err := command.LookPathCommand(b.cfg.ModulesPath + module.File); err != nil {
			slog.Error("module file not found", "file", module.File, "key", module.Key, "path", b.cfg.ModulesPath)
			continue
		}

		tb.Handle(cmdString, b.handleExternalModule)
		botCommands = append(botCommands, tele.Command{Text: cmdString, Description: module.Description})
	}

	slog.Debug("Setting bot commands", "commands", botCommands)
	if err := tb.SetCommands(botCommands); err != nil {
		slog.Error("set commands error", "err", err)
	}
}

func (b *Bot) handleExternalModule(c tele.Context) error {
	sender := c.Sender()
	senderName := ""
	if sender != nil {
		senderName = sender.Username
	}
	slog.Debug("incoming message", "user", senderName, "private", c.Message().Private(), "text_len", len(c.Text()))

	response := b.runExternalModule(c.Message())
	if err := c.Send(response); err != nil {
		slog.Error("send error", "err", err)
		return err
	}
	return nil
}

// handleText is the main entry point for processing messages.
// It decides whether to ignore the message, run a command, or do nothing.
func (b *Bot) handleText(c tele.Context) error {

	sender := c.Sender()
	if sender != nil {
		slog.Debug("processing message from", "user", sender)
	}

	// Only ZBOT admins can send private messages, ignore other messages from other users.
	// if c.Message().Private() {
	// 	return zbotMiddleware.AdminOnly(b.IsAdmin)(b.handleAdminText)(c)
	// }

	response := b.messagesProcessing(c.Message())
	if response == "" {
		return nil
	}

	if err := c.Send(response); err != nil {
		slog.Error("send response error", "err", err)
		return err
	}
	return nil
}

// handleAdminText processes private-chat messages; only reachable by admins via AdminOnly.
func (b *Bot) handleAdminText(c tele.Context) error {
	sender := c.Sender()
	if sender == nil {
		return nil
	}
	slog.Debug("admin message received", "user", sender.Username)

	// TODO: process messages using b.adminCommands
	return nil
}

// handleAddedToGroup processes the bot being added to a group.
// Only admins may add the bot; non-admin inviters get a rejection message
// and the bot leaves the chat immediately.
func (b *Bot) handleAddedToGroup(c tele.Context) error {
	sender := c.Sender()
	if sender == nil || sender.ID == 0 {
		slog.Warn("inviter has no Telegram ID, cannot verify admin status")
		return b.rejectAndLeave(c, "Only admins can add me")
	}

	if !b.IsAdmin(sender.ID) {
		slog.Info("non-admin tried to add the bot", "user_id", sender.ID, "chat_id", c.Chat().ID)
		return b.rejectAndLeave(c, "Only admins can add me")
	}

	b.EnableOrAddChannel(*c.Chat(), *c.Sender()) // Add the channel to the database and the in-memory registry
	b.NotifyAdmins(c, fmt.Sprintf("Bot added to new group: %s (%d) by @%s (%d)", c.Chat().Title, c.Chat().ID, sender.Username, sender.ID))

	return nil
}

// NotifyAdmins sends a message to all configured zbot admins.
func (b *Bot) NotifyAdmins(c tele.Context, message string) {
	slog.Debug("Notify admins", "message", message, "admin_ids", b.cfg.Admins)

	for _, adminID := range b.cfg.Admins {
		admin := &tele.User{ID: adminID}
		msg, err := c.Bot().Send(admin, message)
		if err != nil {
			slog.Error("notify admin error", "admin_id", adminID, "err", err)
			continue
		}
		slog.Debug("notified admin", "admin_id", adminID, "message_id", msg.ID)
	}
}

// EnableOrAddChannel adds a channel to the database.
func (b *Bot) EnableOrAddChannel(chat tele.Chat, sender tele.User) error {
	// Add the channel to the DB or activate it if it already exists
	// Send messages to the admins that the bot has been added to a new group and inform the inviter.

	slog.Info("Checking if channel should be enabled or added", "chat", chat.Title, "chat_id", chat.ID, "inviter", sender.Username, "inviter_id", sender.ID)

	if !b.db.CheckIfChannelExist(chat.ID) {
		slog.Info("adding new channel to database", "chat", chat.Title, "id", chat.ID)
		b.db.AddChannel(chat.ID, chat.Title)
	} else {
		slog.Info("enabling existing channel in database", "chat", chat.Title, "id", chat.ID)
		b.db.EnableChannel(chat.ID)
	}

	return nil
}

// rejectAndLeave sends a rejection message and leaves the chat.
func (b *Bot) rejectAndLeave(c tele.Context, message string) error {
	if err := c.Send(message); err != nil {
		slog.Error("send rejection error", "err", err)
	}

	bot := c.Bot()
	if bot == nil {
		slog.Warn("cannot leave chat: no bot in context")
		return nil
	}

	if err := bot.Leave(c.Chat()); err != nil {
		slog.Error("leave chat error", "chat_id", c.Chat().ID, "err", err)
		return err
	}

	slog.Info("left unauthorized chat", "chat", c.Chat().Title, "chat_id", c.Chat().ID)
	return nil
}

// handleMyChatMember reacts to changes in the bot's own membership status.
// When the bot is kicked or leaves a chat, the channel is removed from the
// database and from the in-memory registry.
func (b *Bot) handleMyChatMember(c tele.Context) error {
	m := c.ChatMember()
	if m == nil || m.NewChatMember == nil || m.Chat == nil {
		return nil
	}

	role := m.NewChatMember.Role
	if role != tele.Kicked && role != tele.Left {
		return nil
	}

	slog.Info("bot removed from chat", "chat", m.Chat.Title, "chat_id", m.Chat.ID, "status", role)

	removed, err := b.db.DisableChannel(m.Chat.ID)
	if err != nil {
		slog.Error("remove channel from db error", "chat_id", m.Chat.ID, "err", err)
	} else if removed {
		slog.Debug("channel removed from db", "chat_id", m.Chat.ID)
	}

	return nil
}

// filterUpdate is the poller middleware that drops spam and ignored messages.
func (b *Bot) filterUpdate(u *tele.Update) bool {
	if u == nil {
		return true
	}
	if u.Message != nil && strings.Contains(u.Message.Text, "spam") &&
		command.GetCommandName(u.Message.Text) != "ignore" {
		return false
	}

	messages := [...]*tele.Message{
		u.Message,
		u.EditedMessage,
		u.ChannelPost,
		u.EditedChannelPost,
		u.BusinessMessage,
		u.EditedBusinessMessage,
		u.GuestMessage,
	}
	for _, message := range messages {
		if message != nil && b.ignoreMessage(message) {
			return false
		}
	}
	return true
}

func (b *Bot) runExternalModule(message *tele.Message) string {
	if message.Sender == nil {
		slog.Warn("external module called with nil sender")
		return ""
	}

	cmd, err := utils.ParseCommand(message.Text)
	if err != nil {
		slog.Error("parse command error", "err", err)
		return ""
	}

	cmdFile, err := utils.GetCommandFile(cmd, b.cfg.Modules)
	if err != nil {
		slog.Error("get command file error", "err", err)
		return ""
	}

	fullPathToBinary, _ := command.LookPathCommand(b.cfg.ModulesPath + cmdFile)

	chatName := ""
	if message.Chat.Type != "private" {
		chatName = message.Chat.Title
	}

	u := repository.NewUser(message.Sender)
	slog.Debug("Running module", "path", fullPathToBinary)
	return utils.RunExternalCommand(fullPathToBinary, u.Username, chatName, strings.TrimSpace(message.Payload))
}

// messagesProcessing decides whether a message is a command for the bot and runs it.
func (b *Bot) messagesProcessing(message *tele.Message) string {

	// Never log the full message struct or its raw text: it can contain
	// tokens, PII or private chat content that would land in zbot.log.
	chatID := int64(0)
	chatType := tele.ChatType("")
	if message.Chat != nil {
		chatID = message.Chat.ID
		chatType = message.Chat.Type
	}
	slog.Debug("message received", "chat_id", chatID, "chat_type", chatType, "text_len", len(message.Text))

	if message.Sender == nil {
		slog.Debug("message has no sender, skipping")
		return ""
	}

	private := message.Chat.Type == "private"
	username := strings.ToLower(message.Sender.Username)

	channel, err := b.resolveChannel(message.Chat)
	if err != nil {
		slog.Error("resolve channel error", "chat", message.Chat.ID, "title", message.Chat.Title, "err", err)
		return ""
	}

	// If the message is not a command, we don't process it.
	if !commandPrefix.MatchString(message.Text) {
		return ""
	}

	slog.Debug("received command", "user", username, "cmd", command.GetCommandName(message.Text), "text_len", len(message.Text))
	return b.cmdProcessing(*message, channel, private)
}

// resolveChannel looks up the stored channel for a Telegram chat by its ID.
func (b *Bot) resolveChannel(chat *tele.Chat) (repository.Channel, error) {
	if chat == nil {
		return repository.Channel{}, errors.New("message has no chat")
	}
	return b.channelRepository.GetChannel(chat.ID)
}

// isBotSelf reports whether sender is the bot itself.
func (b *Bot) isBotSelf(sender *tele.User) bool {
	if sender == nil || b.botUser == nil {
		return false
	}
	if b.botUser.ID != 0 && sender.ID == b.botUser.ID {
		return true
	}
	if b.botUser.Username != "" && sender.Username != "" {
		return strings.EqualFold(sender.Username, b.botUser.Username)
	}
	return false
}

// isExemptFromIgnore reports whether a username belongs to a global administrator or the bot itself.
func (b *Bot) isExemptFromIgnore(username string) bool {
	normalized := repository.NormalizeUsername(username)
	if normalized == "" {
		return false
	}
	if b.botUser != nil && repository.NormalizeUsername(b.botUser.Username) == normalized {
		return true
	}
	for _, admin := range b.admins {
		if repository.NormalizeUsername(admin.Username) == normalized {
			return true
		}
	}
	return false
}

// ignoreMessage reports whether an update should be dropped before all handlers.
func (b *Bot) ignoreMessage(message *tele.Message) bool {
	if message == nil || message.Sender == nil || message.Chat == nil {
		return false
	}
	if message.Chat.Type == "private" || b.IsAdmin(message.Sender.ID) || b.isBotSelf(message.Sender) {
		return false
	}

	username, err := repository.ParseUsername(message.Sender.Username)
	if err != nil {
		return false
	}
	channel, err := b.resolveChannel(message.Chat)
	if err != nil {
		// New channels may not be registered until the next middleware runs.
		return false
	}
	if !channel.IgnoreEnabled {
		return false
	}
	ignored, err := b.db.CheckIgnore(username, channel.ID)
	if err != nil {
		// Fail open so a database error does not block all bot traffic.
		slog.Error("check ignore error", "err", err, "channel_id", channel.ID)
		return false
	}
	return ignored
}

// cmdProcessing runs a command message through the command chain.
func (b *Bot) cmdProcessing(msg tele.Message, channel repository.Channel, private bool) string {

	commandName := command.GetCommandName(msg.Text)
	isIgnoreCommand := commandName == "ignore"
	if isIgnoreCommand && !private {
		if msg.Sender == nil || !b.IsAdmin(msg.Sender.ID) {
			return "You are not an administrator"
		}
		if !channel.IgnoreEnabled {
			slog.Debug("ignore feature disabled", "channel", channel.ID)
			return ignoreFeatureDisabledMessage
		}
	}

	// Check if the definition feature is enabled for this channel.
	if command.IsDefinitionCommand(commandName) && !channel.DefinitionEnabled {
		slog.Debug("definition feature disabled", "channel", channel.ID)
		return "Definition feature is disabled for this channel"
	}

	u := repository.NewUser(msg.Sender)

	messageString := msg.Text

	// When the message is a reply to another message, we need to get the message from ReplyTo.
	if msg.ReplyTo != nil && !isIgnoreCommand {
		if msg.ReplyTo.Sender != nil {
			messageString = fmt.Sprintf("%s %s %s", messageString, msg.ReplyTo.Sender.Username, msg.ReplyTo.Text)
		} else {
			messageString = fmt.Sprintf("%s %s", messageString, msg.ReplyTo.Text)
		}
	}

	return b.commands.Run(commandName, messageString, u, channel, channel.Name, private)
}
