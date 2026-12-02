package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/ollama"
	"github.com/tmc/langchaingo/prompts"
)

func main() {
	var options []ollama.Option
	options = append(options, ollama.WithModel("mistral"))
	llm, err := ollama.New(options...)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	messageFormater := NewMessageFormater("What is the capital of {{.question}}?")

	prompt1 := prompts.NewChatPromptTemplate([]prompts.MessageFormatter{messageFormater})

	choices, err := invoke(ctx, llm, map[string]any{"question": "France"}, prompt1)
	if err != nil {
		log.Fatal(err)
	}

	for _, choice := range choices {
		fmt.Println(choice.GenerationInfo)
		fmt.Println(choice.Content)
	}
}
func invoke(ctx context.Context, llm *ollama.LLM, values map[string]any, prompts ...prompts.ChatPromptTemplate) ([]*llms.ContentChoice, error) {
}
