package conf

import (
	"github.com/spf13/viper"
)

const (
	envTelegramToken = "TELEGRAM_TOKEN"
)

var telegramConf = []string{
	envTelegramToken,
}

type Telegram struct {
	Token string
}

func NewTelegramConf(v *viper.Viper) *Telegram {
	return &Telegram{
		Token: v.GetString(envTelegramToken),
	}
}
