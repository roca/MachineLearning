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

	options = append(options, ollama.WithModel("mistral"))

	llm, err := ollama.New(options...)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	var callOptions []llms.CallOption

	callOptions = append(callOptions, llms.WithMaxTokens(100)) // Set the maximum number of tokens to generate in the response

	completion, err := llms.GenerateFromSinglePrompt(ctx, llm, "Explain quantum physics.", callOptions...)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Response from Ollama:")
	fmt.Println(completion)
}
