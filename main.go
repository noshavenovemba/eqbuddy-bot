package main

import (
	"log"
	"os"

	"github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	// Read token from environment variable TELEGRAM_BOT_TOKEN
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("Please set TELEGRAM_BOT_TOKEN environment variable")
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatalf("Failed to create bot: %v", err)
	}

	log.Printf("Authorized on account %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	// Per-chat simple state: whether the bot has asked for the user's name
	expectingName := make(map[int64]bool)

	for update := range updates {
		if update.Message == nil { // ignore non-message updates
			continue
		}

		chatID := update.Message.Chat.ID
		text := update.Message.Text

		// If user sends /start, ask for their name
		if text == "/start" {
			msg := tgbotapi.NewMessage(chatID, "Hi! What's your name?")
			if _, err := bot.Send(msg); err != nil {
				log.Printf("Failed to send message: %v", err)
			}
			expectingName[chatID] = true
			continue
		}

		// If we are expecting the name from this chat, treat the incoming text as the name
		if expectingName[chatID] {
			name := text
			reply := tgbotapi.NewMessage(chatID, "hi "+name)
			if _, err := bot.Send(reply); err != nil {
				log.Printf("Failed to send message: %v", err)
			}
			// reset state for this chat
			expectingName[chatID] = false
			continue
		}

		// Default reply for other messages
		msg := tgbotapi.NewMessage(chatID, "Send /start to begin — I'll ask your name and say hi!")
		if _, err := bot.Send(msg); err != nil {
			log.Printf("Failed to send default message: %v", err)
		}
	}
}
