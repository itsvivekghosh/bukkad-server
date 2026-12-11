package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/comprehend"
	"github.com/aws/aws-sdk-go-v2/service/comprehend/types"
)

type ComprehendClient interface {
	DetectDominantLanguage(ctx context.Context, text string) ([]types.DominantLanguage, error)
	DetectEntities(ctx context.Context, text, languageCode string) ([]types.Entity, error)
	DetectKeyPhrases(ctx context.Context, text, languageCode string) ([]types.KeyPhrase, error)
	DetectSentiment(ctx context.Context, text, languageCode string) (string, float32, error)
	DetectSyntax(ctx context.Context, text, languageCode string) ([]types.SyntaxToken, error)
	BatchDetectDominantLanguage(ctx context.Context, texts []string) ([][]types.DominantLanguage, error)
	BatchDetectEntities(ctx context.Context, texts []string, languageCode string) ([][]types.Entity, error)
	BatchDetectKeyPhrases(ctx context.Context, texts []string, languageCode string) ([][]types.KeyPhrase, error)
	BatchDetectSentiment(ctx context.Context, texts []string, languageCode string) ([]types.BatchDetectSentimentItemResult, error)
	BatchDetectSyntax(ctx context.Context, texts []string, languageCode string) ([]types.BatchDetectSyntaxItemResult, error)
}

type comprehendClientImpl struct {
	client *comprehend.Client
}

func NewComprehendClient(cfg aws.Config) ComprehendClient {
	return &comprehendClientImpl{
		client: comprehend.NewFromConfig(cfg),
	}
}

func (c *comprehendClientImpl) DetectDominantLanguage(ctx context.Context, text string) ([]types.DominantLanguage, error) {
	output, err := c.client.DetectDominantLanguage(ctx, &comprehend.DetectDominantLanguageInput{
		Text: aws.String(text),
	})
	if err != nil {
		return nil, err
	}
	return output.Languages, nil
}

func (c *comprehendClientImpl) DetectEntities(ctx context.Context, text, languageCode string) ([]types.Entity, error) {
	output, err := c.client.DetectEntities(ctx, &comprehend.DetectEntitiesInput{
		Text:        aws.String(text),
		LanguageCode: types.LanguageCode(languageCode),
	})
	if err != nil {
		return nil, err
	}
	return output.Entities, nil
}

func (c *comprehendClientImpl) DetectKeyPhrases(ctx context.Context, text, languageCode string) ([]types.KeyPhrase, error) {
	output, err := c.client.DetectKeyPhrases(ctx, &comprehend.DetectKeyPhrasesInput{
		Text:        aws.String(text),
		LanguageCode: types.LanguageCode(languageCode),
	})
	if err != nil {
		return nil, err
	}
	return output.KeyPhrases, nil
}

func (c *comprehendClientImpl) DetectSentiment(ctx context.Context, text, languageCode string) (string, float32, error) {
	output, err := c.client.DetectSentiment(ctx, &comprehend.DetectSentimentInput{
		Text:        aws.String(text),
		LanguageCode: types.LanguageCode(languageCode),
	})
	if err != nil {
		return "", 0, err
	}
	if output.SentimentScore != nil && output.SentimentScore.Positive != nil {
		return string(output.Sentiment), float32(*output.SentimentScore.Positive), nil
	}
	return string(output.Sentiment), 0, nil
}

func (c *comprehendClientImpl) DetectSyntax(ctx context.Context, text, languageCode string) ([]types.SyntaxToken, error) {
	output, err := c.client.DetectSyntax(ctx, &comprehend.DetectSyntaxInput{
		Text:        aws.String(text),
		LanguageCode: types.SyntaxLanguageCode(languageCode),
	})
	if err != nil {
		return nil, err
	}
	return output.SyntaxTokens, nil
}

func (c *comprehendClientImpl) BatchDetectDominantLanguage(ctx context.Context, texts []string) ([][]types.DominantLanguage, error) {
	output, err := c.client.BatchDetectDominantLanguage(ctx, &comprehend.BatchDetectDominantLanguageInput{
		TextList: texts,
	})
	if err != nil {
		return nil, err
	}
	var results [][]types.DominantLanguage
	for _, r := range output.ResultList {
		results = append(results, r.Languages)
	}
	return results, nil
}

func (c *comprehendClientImpl) BatchDetectEntities(ctx context.Context, texts []string, languageCode string) ([][]types.Entity, error) {
	output, err := c.client.BatchDetectEntities(ctx, &comprehend.BatchDetectEntitiesInput{
		TextList:      texts,
		LanguageCode:  types.LanguageCode(languageCode),
	})
	if err != nil {
		return nil, err
	}
	var results [][]types.Entity
	for _, r := range output.ResultList {
		results = append(results, r.Entities)
	}
	return results, nil
}

func (c *comprehendClientImpl) BatchDetectKeyPhrases(ctx context.Context, texts []string, languageCode string) ([][]types.KeyPhrase, error) {
	output, err := c.client.BatchDetectKeyPhrases(ctx, &comprehend.BatchDetectKeyPhrasesInput{
		TextList:      texts,
		LanguageCode:  types.LanguageCode(languageCode),
	})
	if err != nil {
		return nil, err
	}
	var results [][]types.KeyPhrase
	for _, r := range output.ResultList {
		results = append(results, r.KeyPhrases)
	}
	return results, nil
}

func (c *comprehendClientImpl) BatchDetectSentiment(ctx context.Context, texts []string, languageCode string) ([]types.BatchDetectSentimentItemResult, error) {
	output, err := c.client.BatchDetectSentiment(ctx, &comprehend.BatchDetectSentimentInput{
		TextList:      texts,
		LanguageCode:  types.LanguageCode(languageCode),
	})
	if err != nil {
		return nil, err
	}
	var results []types.BatchDetectSentimentItemResult
	for _, r := range output.ResultList {
		results = append(results, types.BatchDetectSentimentItemResult{
			Index:       r.Index,
			Sentiment:   r.Sentiment,
			SentimentScore: r.SentimentScore,
		})
	}
	return results, nil
}

func (c *comprehendClientImpl) BatchDetectSyntax(ctx context.Context, texts []string, languageCode string) ([]types.BatchDetectSyntaxItemResult, error) {
	output, err := c.client.BatchDetectSyntax(ctx, &comprehend.BatchDetectSyntaxInput{
		TextList:      texts,
		LanguageCode:  types.SyntaxLanguageCode(languageCode),
	})
	if err != nil {
		return nil, err
	}
	var results []types.BatchDetectSyntaxItemResult
	for _, r := range output.ResultList {
		results = append(results, r)
	}
	return results, nil
}
