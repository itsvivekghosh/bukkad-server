package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/athena"
	"github.com/aws/aws-sdk-go-v2/service/athena/athenatypes"
	"github.com/aws/aws-sdk-go-v2/service/glue"
	"github.com/aws/aws-sdk-go-v2/service/glue/types"
	"github.com/aws/aws-sdk-go-v2/service/comprehend"
	"github.com/aws/aws-sdk-go-v2/service/comprehend/types"
	"github.com/aws/aws-sdk-go-v2/service/rekognition"
	"github.com/aws/aws-sdk-go-v2/service/glue/types"
)

// AthenaTypedClient wraps Athena operations.
type AthenaTypedClient struct {
	client *athena.Client
}

func NewAthenaTypedClient(svc *AwsService) *AthenaTypedClient {
	return &AthenaTypedClient{client: athena.NewFromConfig(svc.Client())}
}

// StartQueryExecution starts a query execution.
func (c *AthenaTypedClient) StartQueryExecution(ctx context.Context, query, catalog, database string) (string, error) {
	out, err := c.client.StartQueryExecution(ctx, &athena.StartQueryExecutionInput{
		QueryString: aws.String(query),
		QueryExecutionContext: &athena.QueryExecutionContext{
			Catalog:  aws.String(catalog),
			Database: aws.String(database),
		},
	})
	if err != nil {
		return "", err
	}
	return *out.QueryExecutionId, nil
}

// GetQueryResults returns query results.
func (c *AthenaTypedClient) GetQueryResults(ctx context.Context, queryExecutionId string) ([]map[string]string, error) {
	out, err := c.client.GetQueryResults(ctx, &athena.GetQueryResultsInput{
		QueryExecutionId: aws.String(queryExecutionId),
	})
	if err != nil {
		return nil, err
	}
	var results []map[string]string
	for _, row := range out.ResultSet.Rows {
		rowData := make(map[string]string)
		for i, col := range out.ResultSet.ResultSetMetadata.ColumnInfo {
			if i < len(row.Data) {
				rowData[out.ResultSet.ResultSetMetadata.ColumnInfo[i].Name] = *row.Data[i].VarCharValue
			}
		}
		results = append(results, rowData)
	}
	return results, nil
}

// GlueTypedClient wraps Glue operations.
type GlueTypedClient struct {
	client *glue.Client
}

func NewGlueTypedClient(svc *AwsService) *GlueTypedClient {
	return &GlueTypedClient{client: glue.NewFromConfig(svc.Client())}
}

// GetDatabase returns a Glue database.
func (c *GlueTypedClient) GetDatabase(ctx context.Context, name string) (*types.Database, error) {
	out, err := c.client.GetDatabase(ctx, &glue.GetDatabaseInput{Name: aws.String(name)})
	if err != nil {
		return nil, err
	}
	return out.Database, nil
}

// ComprehendTypedClient wraps Comprehend operations.
type ComprehendTypedClient struct {
	client *comprehend.Client
}

func NewComprehendTypedClient(svc *AwsService) *ComprehendTypedClient {
	return &ComprehendTypedClient{client: comprehend.NewFromConfig(svc.Client())}
}

// DetectSentiment detects sentiment in text.
func (c *ComprehendTypedClient) DetectSentiment(ctx context.Context, text, lang string) (string, error) {
	out, err := c.client.DetectSentiment(ctx, &comprehend.DetectSentimentInput{
		Text: aws.String(text),
		LanguageCode: comprehendtypes.LanguageCode(lang),
	})
	if err != nil {
		return "", err
	}
	return string(out.Sentiment), nil
}

// RekognitionTypedClient wraps Rekognition.
type RekognitionTypedClient struct {
	client *rekognition.Client
}

func NewRekognitionTypedClient(svc *AwsService) *RekognitionTypedClient {
	return &RekognitionTypedClient{client: rekognition.NewFromConfig(svc.Client())}
}

// DetectLabels detects labels in an image.
func (c *RekognitionTypedClient) DetectLabels(ctx context.Context, imageBucket, imageKey string) ([]string, error) {
	out, err := c.client.DetectLabels(ctx, &rekognition.DetectLabelsInput{
		Image: &rekognitiontypes.Image{
			S3Object: &rekognitiontypes.S3Object{
				Bucket: aws.String(imageBucket),
				Name:   aws.String(imageKey),
			},
		},
		MaxLabels:     aws.Int32(10),
		MinConfidence: aws.Float32(70),
	})
	if err != nil {
		return nil, err
	}
	var labels []string
	for _, l := range out.Labels {
		labels = append(labels, *l.Name)
	}
	return labels, nil
}