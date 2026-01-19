package main

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"poly/m/bot"
	"poly/m/market"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Info: Could not load .env file (using OS env vars)")
	}

	// Get token
	token := strings.TrimSpace(os.Getenv("DISCORD_TOKEN"))
	if token == "" {
		fmt.Println("Error: DISCORD_TOKEN environment variable is not set.")
		return
	}

	if !strings.HasPrefix(token, "Bot ") {
		token = "Bot " + token
	}

	// Create Discord session
	dg, err := discordgo.New(token)
	if err != nil {
		fmt.Println("error creating Discord session,", err)
		return
	}

	// Initialize Market State
	marketState := market.NewState()

	b := bot.New(dg, marketState)

	dg.AddHandler(b.MessageHandler)
	dg.AddHandler(b.InteractionHandler)
	dg.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent

	// Open connection
	err = dg.Open()
	if err != nil {
		fmt.Println("error opening connection,", err)
		return
	}

	// Register commands
	fmt.Println("Registering commands...")
	b.RegisterCommands()

	fmt.Println("Poly is running. Press CTRL-C to exit.")
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	dg.Close()
}
