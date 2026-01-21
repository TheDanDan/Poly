package bot

import (
	"fmt"
	"poly/m/market"
	"strconv"
	"strings"

	"github.com/bwmarrin/discordgo"
)

type Bot struct {
	Session *discordgo.Session
	State   *market.State
}

func New(s *discordgo.Session, state *market.State) *Bot {
	return &Bot{
		Session: s,
		State:   state,
	}
}

func (b *Bot) RegisterCommands() {
	commands := []*discordgo.ApplicationCommand{
		{
			Name:        "balance",
			Description: "Check your point balance",
		},
		{
			Name:        "markets",
			Description: "List active prediction markets",
		},
		{
			Name:        "create",
			Description: "Create a new prediction market",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "question",
					Description: "The question to bet on",
					Required:    true,
				},
			},
		},
		{
			Name:        "buy",
			Description: "Buy shares in a market",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionInteger,
					Name:        "market_id",
					Description: "ID of the market",
					Required:    true,
				},
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "outcome",
					Description: "YES or NO",
					Required:    true,
					Choices: []*discordgo.ApplicationCommandOptionChoice{
						{Name: "Yes", Value: "YES"},
						{Name: "No", Value: "NO"},
					},
				},
				{
					Type:        discordgo.ApplicationCommandOptionNumber,
					Name:        "amount",
					Description: "Amount of currency to spend",
					Required:    true,
				},
			},
		},
	}

	for _, cmd := range commands {
		_, err := b.Session.ApplicationCommandCreate(b.Session.State.User.ID, "", cmd)
		if err != nil {
			fmt.Printf("Cannot create command %v: %v\n", cmd.Name, err)
		}
	}
}

// Core Logic Methods (Shared)
func (b *Bot) LogicBalance(userID, username string) string {
	user := b.State.GetUser(userID)
	// Display as BTC (div 1e8)
	balanceDisplay := float64(user.Balance) / float64(market.Polys)
	return fmt.Sprintf("User %s has %.8f points.", username, balanceDisplay)
}

func (b *Bot) LogicMarkets() string {
	b.State.Mu.RLock()
	defer b.State.Mu.RUnlock()

	if len(b.State.Markets) == 0 {
		return "No active markets."
	}
	var sb strings.Builder
	sb.WriteString("**Active Markets**:\n")
	for _, m := range b.State.Markets {
		if !m.Resolved {
			prob := m.GetProb() * 100
			sb.WriteString(fmt.Sprintf("ID: %d | Q: %s | Yes: %.1f%%\n", m.ID, m.Question, prob))
		}
	}
	return sb.String()
}

func (b *Bot) LogicCreate(userID, question string) string {
	m := b.State.CreateMarket(question, userID)
	return fmt.Sprintf("Market Created! ID: %d | Question: %s", m.ID, m.Question)
}

func (b *Bot) LogicBuy(userID string, marketID int, outcomeStr string, amount float64) string {
	// Convert amount (float) to Satoshis (int64)
	amountSats := int64(amount * float64(market.Polys))

	// Normalize outcome
	outcomeStr = strings.ToUpper(outcomeStr)
	var outcome market.ShareType
	switch outcomeStr {
	case "YES", "Y":
		outcome = market.ShareYes
	case "NO", "N":
		outcome = market.ShareNo
	default:
		return "Invalid outcome. Use YES or NO."
	}

	msg, err := b.State.Buy(userID, marketID, outcome, amountSats)
	if err != nil {
		return "Error: " + err.Error()
	}
	return msg
}

// Handlers
func (b *Bot) InteractionHandler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}

	data := i.ApplicationCommandData()
	var content string

	switch data.Name {
	case "balance":
		content = b.LogicBalance(i.Member.User.ID, i.Member.User.Username)

	case "markets":
		content = b.LogicMarkets()

	case "create":
		question := data.Options[0].StringValue()
		content = b.LogicCreate(i.Member.User.ID, question)

	case "buy":
		var marketID int
		var outcomeStr string
		var amount float64

		for _, opt := range data.Options {
			if opt.Name == "market_id" {
				marketID = int(opt.IntValue())
			}
			if opt.Name == "outcome" {
				outcomeStr = opt.StringValue()
			}
			if opt.Name == "amount" {
				amount = opt.FloatValue()
			}
		}
		content = b.LogicBuy(i.Member.User.ID, marketID, outcomeStr, amount)
	}

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: content,
		},
	})
}

func (b *Bot) MessageHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}
	if !strings.HasPrefix(m.Content, "!") {
		return
	}

	args := strings.Fields(m.Content)
	if len(args) == 0 {
		return
	}
	cmd := strings.ToLower(args[0])

	var response string

	switch cmd {
	case "!balance":
		response = b.LogicBalance(m.Author.ID, m.Author.Username)
	case "!markets":
		response = b.LogicMarkets()
	case "!create":
		// !create <question>
		if len(args) < 2 {
			response = "Usage: !create <question>"
		} else {
			question := strings.Join(args[1:], " ")
			// Strip quotes if present
			question = strings.Trim(question, "\"")
			response = b.LogicCreate(m.Author.ID, question)
		}
	case "!buy":
		// !buy <id> <outcome> <amount>
		if len(args) < 4 {
			response = "Usage: !buy <market_id> <YES/NO> <amount>"
		} else {
			id, err := strconv.Atoi(args[1])
			if err != nil {
				response = "Invalid Market ID"
			} else {
				outcome := args[2]
				amount, err2 := strconv.ParseFloat(args[3], 64)
				if err2 != nil {
					response = "Invalid Amount"
				} else {
					response = b.LogicBuy(m.Author.ID, id, outcome, amount)
				}
			}
		}
	}

	if response != "" {
		s.ChannelMessageSend(m.ChannelID, response)
	}
}
