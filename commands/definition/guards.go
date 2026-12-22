package command_definition

import (
	command "github.com/ssalvatori/zbot-telegram/commands"
)

// privateGuard returns command.ErrNextCommand for private messages so
// definition commands are skipped.
func privateGuard(private bool) error {
	if private {
		return command.ErrNextCommand
	}
	return nil
}

// channelGuard returns command.ErrLearnDisabledChannel when definition
// commands are disabled for the channel.
func channelGuard(channelName string) error {
	if command.CheckLearnCommandOnChannel(channelName) {
		return command.ErrLearnDisabledChannel
	}
	return nil
}
