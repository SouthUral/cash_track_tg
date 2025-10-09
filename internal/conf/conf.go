package conf

import (
	"log/slog"

	"github.com/spf13/viper"

	"github.com/SouthUral/cash_track_tg/internal/errs"
)

type Config struct {
	Telegram *Telegram
	v        *viper.Viper
}

func New() *Config {
	v := viper.New()
	v.AutomaticEnv()

	conf := Config{
		v:        v,
		Telegram: NewTelegramConf(v),
	}

	err := checkConfLoad(v, telegramConf)
	if err != nil {
		panic(err)
	}

	return &conf
}

func checkConfLoad(v *viper.Viper, configs ...[]string) error {
	var err error

	for _, confT := range configs {
		for _, conf := range confT {
			if !v.IsSet(conf) {
				if err == nil {
					err = errs.LoadConf("configs did`t load")
				}

				slog.Error("the config: " + conf + " is not loaded")
			}
		}
	}

	return err
}
