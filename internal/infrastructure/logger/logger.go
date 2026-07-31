package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type Config struct {
	AppName       string `envconfig:"APP_NAME" required:"true"`
	AppVersion    string `envconfig:"APP_VERSION" required:"true"`
	Level         string `envconfig:"LOGGER_LEVEL" default:"debug"`
	PrettyConsole bool   `envconfig:"LOGGER_PRETTY_CONSOLE" default:"false"`
}

func Init(c Config) {
	zerolog.TimeFieldFormat = time.RFC3339

	level, err := zerolog.ParseLevel(c.Level)
	if err != nil {
		level = zerolog.InfoLevel
		log.Warn().Err(err).Msgf("Invalid log level '%s', using %s", c.Level, level)
	}
	zerolog.SetGlobalLevel(level)
	log.Logger = log.With().
			Str("app_name", c.AppName).
			Str("app_version", c.AppVersion).
			Logger()

	if c.PrettyConsole {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: "15:04:05"})
		log.Logger = log.With().Caller().Logger()
	} 

	log.Info().Msg("Logger initialized")
}
