package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/cache"
	"github.com/tmc/langchaingo/llms/cache/inmemory"
	"github.com/tmc/langchaingo/llms/ollama"
)

/*
The Ollama LLM is a loaclly hosted.
So there is no need for an API key or any other authentication.
You must have the Ollama app installed and running on your machine for this to work.
You also have to pull the model by the command "ollama pull <model_name>" before you can use it.
*/

func main() {
	var options []ollama.Option
	options = append(options, ollama.WithModel("mistral"))

	ctx := context.Background()

	var llm llms.Model

	// base LLM is ollama/llama2.
	llm, err := ollama.New(options...)
	if err != nil {
		log.Fatal(err)
	}
	// create a new inmemory cache backend that caches results for one minute.
	mem, err := inmemory.New(ctx, inmemory.WithExpiration(time.Minute))
	if err != nil {
		log.Fatal(err)
	}

	// wrap the base LLM to make it caching.
	llm = cache.New(llm, mem)

	now := time.Now()
	completion, err := llms.GenerateFromSinglePrompt(ctx, llm,
		"Who is the presidfent on Nigeria?",
		llms.WithTemperature(0.7),
	)
	if err != nil {
		log.Fatal(err)
	}
	duration := time.Since(now)

	fmt.Println("Response from Ollama:", duration)
	fmt.Println(completion)

	now = time.Now()
	completion2, err := llms.GenerateFromSinglePrompt(ctx, llm,
		"Who is the presidfent on Nigeria?",
		llms.WithTemperature(0.7),
		// ollama.WithContextCache(cache),
	)
	if err != nil {
		log.Fatal(err)
	}
	duration = time.Since(now)

	fmt.Println("Response from Ollama:", duration)
	fmt.Println(completion2)
}
