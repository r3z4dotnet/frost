package bot

import (
	"fmt"
	"log/slog"

	"github.com/Tnze/go-mc/bot"
	"github.com/Tnze/go-mc/bot/basic"
)

var Client *bot.Client

func Initialize() error {
	Client = bot.NewClient()

	Client.Auth = bot.Auth{
		Name: "BotPlayer",
	}

	basic.NewPlayer(Client, basic.DefaultSettings, basic.EventsListener{})

	if err := Client.JoinServer("localhost:25565"); err != nil {
		return fmt.Errorf("joining game: %w", err)
	}

	for {
		if err := Client.HandleGame(); err != nil {
			slog.Error("Client", "err", fmt.Errorf("handling game: %w", err))
		}
	}
}
