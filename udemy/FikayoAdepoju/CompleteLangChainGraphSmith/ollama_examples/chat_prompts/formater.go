package main

import "github.com/tmc/langchaingo/llms"

type HumanChatMessage struct {
	Content string
}

// GetType gets the type of the message.
func (h *HumanChatMessage) GetType() llms.ChatMessageType {
	return llms.ChatMessageTypeHuman
}

// GetContent gets the content of the message.
func (h *HumanChatMessage) GetContent() string {
	return h.Content
}

type MessageFormater struct {
	message string
}

func (f *MessageFormater) FormatMessages(values map[string]any) ([]llms.ChatMessage, error) {
	return []llms.ChatMessage{
		&HumanChatMessage{Content: f.message},
	}, nil
}
func (f *MessageFormater) GetInputVariables() []string {
	return []string{"question"}
}

func NewMessageFormater(message string) *MessageFormater {
	return &MessageFormater{
		message: message,
	}
}
