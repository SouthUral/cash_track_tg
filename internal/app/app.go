package app

import (
	"github.com/SouthUral/cash_track_tg/internal/conf"
	"github.com/SouthUral/cash_track_tg/internal/transport"
)

func StartApp(config *conf.Config) {
	mockUsecase := struct{}{}

	bot, err := transport.NewTelegramBot(config.Telegram, mockUsecase)
	if err != nil {
		panic(err)
	}

	if err := bot.RunPolling(); err != nil {
		panic(err)
	}
}
