package bot

import (
	"fmt"
	"log/slog"

	"github.com/Tnze/go-mc/bot"
	"github.com/Tnze/go-mc/bot/basic"
	"github.com/Tnze/go-mc/chat"
)

var Client *bot.Client
var Player *basic.Player

func Initialize() error {
	slog.Info("creating player")

	Client = bot.NewClient()
	Client.Auth = bot.Auth{
		Name: "BotPlayer",
	}

	Player = basic.NewPlayer(Client, basic.DefaultSettings, basic.EventsListener{
		GameStart: func() error {
			slog.Info("Successfully spawned into world")
			return nil
		},
		Disconnect: func(reason chat.Message) error {
			slog.Warn("Disconnected by server", "reason", reason.String())
			return nil
		},
	})

	slog.Info("joining server")

	if err := Client.JoinServer("localhost:25565"); err != nil {
		return fmt.Errorf("joining game: %w", err)
	}

	slog.Info("starting game loop")

	for {
		if err := Client.HandleGame(); err != nil {
			return fmt.Errorf("handling game loop: %w", err)
		}
	}
}
