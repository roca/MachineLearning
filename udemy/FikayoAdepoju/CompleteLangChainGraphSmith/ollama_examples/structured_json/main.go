package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/ollama"
)

var presidentSchema = `{
		"name": "president_info_schema",
		"description": "Gets information about the president",
		"parameters": {
			"type": "object",
			"properties": {
				"name": {
					"type": "string",
					"description": "The name of the president"
				},
				"country": {
					"type": "string",
					"description": "The country of the president"
				},
				"age": {
					"type": "integer",
					"description": "The age of the president"
				},
				"required": ["name", "country", "age"]
			}
		}
}`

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

	systemPrompt := fmt.Sprintf("You are a helpful assistant that provides information about the president in JSON format according to the following schema:\n\n %s\n\n", presidentSchema)
	fmt.Println("System Prompt:")
	fmt.Println(systemPrompt)

	messages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt),
		llms.TextParts(llms.ChatMessageTypeHuman, "Who is the president of the country whos capital is Washington D.C.? Respond in JSON format according to the schema provided."),
	}

	fmt.Println("Response from Ollama:")
	completion, err := llm.GenerateContent(ctx, messages, llms.WithTemperature(0.0))
	if err != nil {
		log.Fatal(err)
	}

	for _, choice := range completion.Choices {
		// fmt.Println(choice.GenerationInfo)
		fmt.Println(choice.Content)
	}

	fmt.Println("\n\nDone streaming responses.")
}
