package transport

import (
	"fmt"
	"log"
	"time"

	"github.com/SouthUral/cash_track_tg/internal/conf"
	"github.com/SouthUral/cash_track_tg/internal/transport/controllers"

	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"
	"github.com/PaulSonOfLars/gotgbot/v2/ext/handlers"
)

type usecase interface {
}

type tgBot struct {
	bot        *gotgbot.Bot
	updater    *ext.Updater
	dispatcher *ext.Dispatcher
}

func NewTelegramBot(conf *conf.Telegram, usecase usecase) (*tgBot, error) {
	bot, err := gotgbot.NewBot(conf.Token, nil)
	if err != nil {
		return nil, err
	}

	// Create updater and dispatcher.
	dispatcher := ext.NewDispatcher(&ext.DispatcherOpts{
		// If an error is returned by a handler, log it and continue going.
		Error: func(b *gotgbot.Bot, ctx *ext.Context, err error) ext.DispatcherAction {
			log.Println("an error occurred while handling update:", err.Error())
			return ext.DispatcherActionNoop
		},
		MaxRoutines: ext.DefaultMaxRoutines,
	})

	updater := ext.NewUpdater(dispatcher, nil)

	tgBot := tgBot{
		bot:        bot,
		updater:    updater,
		dispatcher: dispatcher,
	}

	tgBot.registeringHandlers()

	return &tgBot, nil
}

func (r *tgBot) registeringHandlers() {
	h := controllers.NewFirts()

	r.dispatcher.AddHandler(handlers.NewCommand("start", h.Start))
	r.dispatcher.AddHandler(handlers.NewCommand("info", h.Info))

}

func (r *tgBot) RunPolling() error {
	// Start receiving updates.
	err := r.updater.StartPolling(r.bot, &ext.PollingOpts{
		DropPendingUpdates: true,
		GetUpdatesOpts: &gotgbot.GetUpdatesOpts{
			Timeout: 9,
			RequestOpts: &gotgbot.RequestOpts{
				Timeout: time.Second * 10,
			},
		},
	})

	if err != nil {
		return fmt.Errorf("failed to start polling: %w", err)
	}

	log.Printf("%s has been started...\n", r.bot.User.Username)

	// Idle, to keep updates coming in, and avoid bot stopping.
	r.updater.Idle()

	return nil
}
