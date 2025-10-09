package controllers

import (
	"fmt"
	"log/slog"

	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"
)

type First struct {
}

func NewFirts() *First {
	return &First{}
}

func (r *First) Start(bot *gotgbot.Bot, ctx *ext.Context) error {
	_, err := ctx.EffectiveMessage.Reply(
		bot,
		fmt.Sprintf("Hello, I'm @%s.\nI am a sample bot to demonstrate how file sending works.\n\nTry the /source or /info commands!", bot.User.Username),
		&gotgbot.SendMessageOpts{
			ParseMode: "HTML",
		})

	if err != nil {
		return fmt.Errorf("failed to send start message: %w", err)
	}

	slog.Info(ctx.Message.AuthorSignature)

	return nil
}

func (r *First) Info(bot *gotgbot.Bot, ctx *ext.Context) error {
	_, err := ctx.EffectiveMessage.Reply(
		bot,
		"avalible commands:\n test_command_1,\ntest_command_2\n",
		&gotgbot.SendMessageOpts{
			ParseMode: "HTML",
		})

	if err != nil {
		return fmt.Errorf("failed to send start message: %w", err)
	}

	slog.Info(ctx.Message.AuthorSignature)

	return nil
}
