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
		"Reply every prompt in French.",
		nil,
	)

	chatPrompTemplate2 := prompts.NewHumanMessagePromptTemplate(
		"What is the population of {{.country}}?",
		[]string{"country"},
	)

	template := prompts.NewChatPromptTemplate(
		[]prompts.MessageFormatter{chatPrompTemplate1, chatPrompTemplate2},
	)

	prompt, err := template.FormatPrompt(map[string]any{"country": "Nigeria"})
	if err != nil {
		log.Fatal(err)
	}

	chatMessages := prompt.Messages()

	var messagesContent []llms.MessageContent
	for _, message := range chatMessages {
		messagesContent = append(messagesContent, llms.TextParts(message.GetType(), message.GetContent()))
	}

	fmt.Println("Response from Ollama:")
	completion, err := llm.GenerateContent(ctx, messagesContent, llms.WithTemperature(0.7))
	if err != nil {
		log.Fatal(err)
	}

	for _, choice := range completion.Choices {
		fmt.Println(choice.GenerationInfo)
		fmt.Println(choice.Content)
	}

}
