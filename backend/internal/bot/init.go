package bot

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/Tnze/go-mc/bot"
	"github.com/Tnze/go-mc/bot/basic"
)

var Client *bot.Client
var Player *basic.Player

func Init() error {
	// Creating bot player
	slog.Info("creating bot player")
	Client = bot.NewClient()
	Client.Auth = bot.Auth{
		Name: "bot",
	}
	Player = basic.NewPlayer(Client, basic.DefaultSettings, basic.EventsListener{})

	// Connecting bot to server
	slog.Info("connecting bot to server")
	if err := Client.JoinServer("localhost:25565"); err != nil {
		return fmt.Errorf("connecting bot to server: %w", err)
	}

	// Handling bot game
	slog.Info("handling bot game")
	go func() {
		if err := Client.HandleGame(); err != nil {
			slog.Error("handling bot game", "err", err)
			os.Exit(1)
		}
	}()

	// Starting bot background routines
	slog.Info("starting bot background routines")
	startBackgroundRoutines()

	slog.Info("started bot successfully")
	return nil
}
