package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/ollama"
)

func main() {
	var options []ollama.Option

	options = append(options, ollama.WithModel("gemma3"))

	llm, err := ollama.New(options...)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	var callOptions []llms.CallOption

	// callOptions = append(callOptions, llms.WithJSONMode())       // Enable JSON mode for structured output
	callOptions = append(callOptions, llms.WithTemperature(0.0)) // Set temperature to 0 for deterministic output

	systemPrompt := "You are a helpful assistant that provides information about the NBA."
	fmt.Println("System Prompt:")
	fmt.Println(systemPrompt)

	messages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt),
		llms.TextParts(llms.ChatMessageTypeHuman, "Tell me about the NBA."),
	}

	fmt.Println("Response from Ollama:")
	completion, err := llm.GenerateContent(ctx, messages, llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
		fmt.Print(string(chunk))
		return nil
	}))
	if err != nil {
		log.Fatal(err)
	}
	_ = completion

	fmt.Println("\n\nDone streaming responses.")
}
