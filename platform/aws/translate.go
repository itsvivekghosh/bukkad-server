package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/translate"
	"github.com/aws/aws-sdk-go-v2/service/translate/types"
)

// TranslateClient defines the interface for AWS Translate operations
type TranslateClient interface {
	TranslateText(ctx context.Context, text, sourceLanguageCode, targetLanguageCode string) (string, string, string, error)
	ListLanguages(ctx context.Context) ([]types.Language, error)
	ImportTerminology(ctx context.Context, name, description string, mergeStrategy types.MergeStrategy, data *types.TerminologyData, encryptionKey *types.EncryptionKey) (*types.TerminologyProperties, error)
	ListTerminologies(ctx context.Context, maxResults int32) ([]types.TerminologyProperties, error)
	GetTerminology(ctx context.Context, name, terminologyDataFormat string) (*types.TerminologyDataLocation, *types.TerminologyProperties, error)
	DeleteTerminology(ctx context.Context, name string) error
}

// translateClientImpl implements TranslateClient using AWS SDK v2
type translateClientImpl struct {
	client *translate.Client
}

// NewTranslateClient creates a new Translate client
func NewTranslateClient(cfg aws.Config) TranslateClient {
	return &translateClientImpl{
		client: translate.NewFromConfig(cfg),
	}
}

func (c *translateClientImpl) TranslateText(ctx context.Context, text, sourceLanguageCode, targetLanguageCode string) (string, string, string, error) {
	output, err := c.client.TranslateText(ctx, &translate.TranslateTextInput{
		Text:               aws.String(text),
		SourceLanguageCode: aws.String(sourceLanguageCode),
		TargetLanguageCode: aws.String(targetLanguageCode),
	})
	if err != nil {
		return "", "", "", err
	}
	return aws.ToString(output.TranslatedText), aws.ToString(output.SourceLanguageCode), aws.ToString(output.TargetLanguageCode), nil
}

func (c *translateClientImpl) ListLanguages(ctx context.Context) ([]types.Language, error) {
	var langs []types.Language
	paginator := translate.NewListLanguagesPaginator(c.client, &translate.ListLanguagesInput{})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		langs = append(langs, output.Languages...)
	}
	return langs, nil
}

func (c *translateClientImpl) ImportTerminology(ctx context.Context, name, description string, mergeStrategy types.MergeStrategy, data *types.TerminologyData, encryptionKey *types.EncryptionKey) (*types.TerminologyProperties, error) {
	output, err := c.client.ImportTerminology(ctx, &translate.ImportTerminologyInput{
		Name:            aws.String(name),
		Description:     aws.String(description),
		MergeStrategy:   mergeStrategy,
		TerminologyData: data,
		EncryptionKey:   encryptionKey,
	})
	if err != nil {
		return nil, err
	}
	return output.TerminologyProperties, nil
}

func (c *translateClientImpl) ListTerminologies(ctx context.Context, maxResults int32) ([]types.TerminologyProperties, error) {
	var props []types.TerminologyProperties
	paginator := translate.NewListTerminologiesPaginator(c.client, &translate.ListTerminologiesInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		props = append(props, output.TerminologyPropertiesList...)
	}
	return props, nil
}

func (c *translateClientImpl) GetTerminology(ctx context.Context, name, terminologyDataFormat string) (*types.TerminologyDataLocation, *types.TerminologyProperties, error) {
	output, err := c.client.GetTerminology(ctx, &translate.GetTerminologyInput{
		Name:                  aws.String(name),
		TerminologyDataFormat: types.TerminologyDataFormat(terminologyDataFormat),
	})
	if err != nil {
		return nil, nil, err
	}
	return output.TerminologyDataLocation, output.TerminologyProperties, nil
}

func (c *translateClientImpl) DeleteTerminology(ctx context.Context, name string) error {
	_, err := c.client.DeleteTerminology(ctx, &translate.DeleteTerminologyInput{
		Name: aws.String(name),
	})
	return err
}
