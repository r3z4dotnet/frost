package bot

import (
	"fmt"
	"log/slog"

	"github.com/Tnze/go-mc/bot"
	"github.com/Tnze/go-mc/bot/basic"
)

var Client *bot.Client
var Player *basic.Player

func Initialize() error {
	slog.Info("creating player")
	Client = bot.NewClient()
	Client.Auth = bot.Auth{
		Name: "bot",
	}
	Player = basic.NewPlayer(Client, basic.DefaultSettings, basic.EventsListener{})

	slog.Info("joining server")
	if err := Client.JoinServer("localhost:25565"); err != nil {
		return fmt.Errorf("joining game: %w", err)
	}

	slog.Info("starting game loop")
	if err := Client.HandleGame(); err != nil {
		return fmt.Errorf("handling game loop: %w", err)
	}

	return nil
}
