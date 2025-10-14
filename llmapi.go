package main

import (
	"context"
	"os"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func LlmInteract(prompt string) (string, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	model := "gpt-5-nano"
	systemMessage := `You are given the results of programming news websites scrapping and should reply with a summary of those news,
	they generally are on the same topic but some are incorrect or irrelevant so you should judge to include or not, they generellay
	are about the latest 1 day of news of a tech topic, reply with 100 words maximum`
	client := openai.NewClient(
		option.WithAPIKey(apiKey), // or set OPENAI_API_KEY in your env
	)
	chatCompletion, err := client.Chat.Completions.New(context.TODO(), openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(systemMessage),
			openai.UserMessage(prompt),
		},
		Model:       model,
		ServiceTier: "flex",
	})
	if err != nil {
		return "", err
	}
	aiResponse := chatCompletion.Choices[0].Message.Content
	return aiResponse, nil
}
