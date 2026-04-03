package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

func newClient() anthropic.Client {
	return anthropic.NewClient(
		option.WithAPIKey(os.Getenv("ANTHROPIC_API_KEY")),
	)
}

func ask(client anthropic.Client, messages []anthropic.MessageParam) string {
	message, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeHaiku4_5,
		MaxTokens: 100,
		Messages:  messages,
	})
	if err != nil {
		log.Fatal(err)
	}
	return message.Content[0].Text
}

// source .env && go run main.go
func main() {
	client := newClient()

	firstAnswer := ask(client, []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock("What is 1+1?")),
	})
	fmt.Println(firstAnswer)

	secondAnswer := ask(client, []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock("What is 1+1?")),
		anthropic.NewUserMessage(anthropic.NewTextBlock(firstAnswer)),
		anthropic.NewUserMessage(anthropic.NewTextBlock("Can you add 5 more to it?")),
	})
	fmt.Println(secondAnswer)
}
