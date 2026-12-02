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

	chatPrompTemplate1 := prompts.NewSystemMessagePromptTemplate(
		"Reply every prompt in {{.language}}.",
		[]string{"language"},
	)

	chatPrompTemplate2 := prompts.NewHumanMessagePromptTemplate(
		"What is the population of {{.country}}?",
		[]string{"country"},
	)

	template := prompts.NewChatPromptTemplate(
		[]prompts.MessageFormatter{chatPrompTemplate1, chatPrompTemplate2},
	)

	prompt, err := template.FormatPrompt(map[string]any{
		"country":  "United States",
		"language": "French",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Response from Ollama:")
	completion, err := llm.Call(ctx, prompt.String(), llms.WithTemperature(0.7))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(completion)
}
