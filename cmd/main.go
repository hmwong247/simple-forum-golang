package main

import (
	"main/api"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func init() {
	// zerolog
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.DateTime})
	zerolog.SetGlobalLevel(zerolog.DebugLevel)
	log.Warn().Str("LOG_LEVEL", zerolog.GlobalLevel().String()).Msg("zerolog global config")
}

func main() {
	server := api.NewAPIServer(":9600")
	server.Run()
}
