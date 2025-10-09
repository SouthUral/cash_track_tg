package main

import (
	"log/slog"

	"github.com/joho/godotenv"

	"github.com/SouthUral/cash_track_tg/internal/app"
	"github.com/SouthUral/cash_track_tg/internal/conf"
)

func init() {
	// loads values from .env into the system
	if err := godotenv.Load(".env"); err != nil {
		slog.Error("No .env file found")
	}
}

func main() {
	slog.Info("start telegram bot")

	config := conf.New()

	app.StartApp(config)
}
