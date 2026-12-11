package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rekognition"
	"github.com/aws/aws-sdk-go-v2/service/rekognition/types"
)

// RekognitionClient defines the interface for AWS Rekognition operations
type RekognitionClient interface {
	DetectLabels(ctx context.Context, imageBytes []byte, maxLabels int32, minConfidence float32) ([]types.Label, error)
	DetectFaces(ctx context.Context, imageBytes []byte, attributes []types.Attribute) ([]types.FaceDetail, error)
	CompareFaces(ctx context.Context, sourceImage, targetImage []byte, similarityThreshold float32) ([]types.CompareFacesMatch, error)
	RecognizeCelebrities(ctx context.Context, imageBytes []byte) ([]types.Celebrity, error)
	DetectText(ctx context.Context, imageBytes []byte) ([]types.TextDetection, error)
	DetectModerationLabels(ctx context.Context, imageBytes []byte, minConfidence float32) ([]types.ModerationLabel, error)
	DetectProtectiveEquipment(ctx context.Context, imageBytes []byte) ([]types.ProtectiveEquipmentPerson, error)
	SearchFacesByImage(ctx context.Context, collectionID string, imageBytes []byte, maxFaces int32, faceMatchThreshold float32) ([]types.FaceMatch, error)
	IndexFaces(ctx context.Context, collectionID string, imageBytes []byte, externalImageID string, maxFaces int32, qualityFilter types.QualityFilter) ([]types.FaceRecord, error)
	SearchFaces(ctx context.Context, collectionID, faceID string, maxFaces int32, faceMatchThreshold float32) ([]types.FaceMatch, error)
	ListCollections(ctx context.Context, maxResults int32) ([]string, error)
	CreateCollection(ctx context.Context, collectionID string) error
	DeleteCollection(ctx context.Context, collectionID string) error
	DeleteFaces(ctx context.Context, collectionID string, faceIDs []string) error
	ListFaces(ctx context.Context, collectionID string, maxResults int32) ([]types.Face, error)
}

// rekognitionClientImpl implements RekognitionClient using AWS SDK v2
type rekognitionClientImpl struct {
	client *rekognition.Client
}

// NewRekognitionClient creates a new Rekognition client
func NewRekognitionClient(cfg aws.Config) RekognitionClient {
	return &rekognitionClientImpl{
		client: rekognition.NewFromConfig(cfg),
	}
}

func (c *rekognitionClientImpl) DetectLabels(ctx context.Context, imageBytes []byte, maxLabels int32, minConfidence float32) ([]types.Label, error) {
	output, err := c.client.DetectLabels(ctx, &rekognition.DetectLabelsInput{
		Image:         &types.Image{Bytes: imageBytes},
		MaxLabels:     aws.Int32(maxLabels),
		MinConfidence: aws.Float32(minConfidence),
	})
	if err != nil {
		return nil, err
	}
	return output.Labels, nil
}

func (c *rekognitionClientImpl) DetectFaces(ctx context.Context, imageBytes []byte, attributes []types.Attribute) ([]types.FaceDetail, error) {
	output, err := c.client.DetectFaces(ctx, &rekognition.DetectFacesInput{
		Image:      &types.Image{Bytes: imageBytes},
		Attributes: attributes,
	})
	if err != nil {
		return nil, err
	}
	return output.FaceDetails, nil
}

func (c *rekognitionClientImpl) CompareFaces(ctx context.Context, sourceImage, targetImage []byte, similarityThreshold float32) ([]types.CompareFacesMatch, error) {
	output, err := c.client.CompareFaces(ctx, &rekognition.CompareFacesInput{
		SourceImage:         &types.Image{Bytes: sourceImage},
		TargetImage:         &types.Image{Bytes: targetImage},
		SimilarityThreshold: aws.Float32(similarityThreshold),
	})
	if err != nil {
		return nil, err
	}
	return output.FaceMatches, nil
}

func (c *rekognitionClientImpl) RecognizeCelebrities(ctx context.Context, imageBytes []byte) ([]types.Celebrity, error) {
	output, err := c.client.RecognizeCelebrities(ctx, &rekognition.RecognizeCelebritiesInput{
		Image: &types.Image{Bytes: imageBytes},
	})
	if err != nil {
		return nil, err
	}
	return output.CelebrityFaces, nil
}

func (c *rekognitionClientImpl) DetectText(ctx context.Context, imageBytes []byte) ([]types.TextDetection, error) {
	output, err := c.client.DetectText(ctx, &rekognition.DetectTextInput{
		Image: &types.Image{Bytes: imageBytes},
	})
	if err != nil {
		return nil, err
	}
	return output.TextDetections, nil
}

func (c *rekognitionClientImpl) DetectModerationLabels(ctx context.Context, imageBytes []byte, minConfidence float32) ([]types.ModerationLabel, error) {
	output, err := c.client.DetectModerationLabels(ctx, &rekognition.DetectModerationLabelsInput{
		Image:         &types.Image{Bytes: imageBytes},
		MinConfidence: aws.Float32(minConfidence),
	})
	if err != nil {
		return nil, err
	}
	return output.ModerationLabels, nil
}

func (c *rekognitionClientImpl) DetectProtectiveEquipment(ctx context.Context, imageBytes []byte) ([]types.ProtectiveEquipmentPerson, error) {
	output, err := c.client.DetectProtectiveEquipment(ctx, &rekognition.DetectProtectiveEquipmentInput{
		Image: &types.Image{Bytes: imageBytes},
	})
	if err != nil {
		return nil, err
	}
	return output.Persons, nil
}

func (c *rekognitionClientImpl) SearchFacesByImage(ctx context.Context, collectionID string, imageBytes []byte, maxFaces int32, faceMatchThreshold float32) ([]types.FaceMatch, error) {
	output, err := c.client.SearchFacesByImage(ctx, &rekognition.SearchFacesByImageInput{
		CollectionId:       aws.String(collectionID),
		Image:              &types.Image{Bytes: imageBytes},
		MaxFaces:           aws.Int32(maxFaces),
		FaceMatchThreshold: aws.Float32(faceMatchThreshold),
	})
	if err != nil {
		return nil, err
	}
	return output.FaceMatches, nil
}

func (c *rekognitionClientImpl) IndexFaces(ctx context.Context, collectionID string, imageBytes []byte, externalImageID string, maxFaces int32, qualityFilter types.QualityFilter) ([]types.FaceRecord, error) {
	output, err := c.client.IndexFaces(ctx, &rekognition.IndexFacesInput{
		CollectionId:    aws.String(collectionID),
		Image:           &types.Image{Bytes: imageBytes},
		ExternalImageId: aws.String(externalImageID),
		MaxFaces:        aws.Int32(maxFaces),
		QualityFilter:   qualityFilter,
	})
	if err != nil {
		return nil, err
	}
	return output.FaceRecords, nil
}

func (c *rekognitionClientImpl) SearchFaces(ctx context.Context, collectionID, faceID string, maxFaces int32, faceMatchThreshold float32) ([]types.FaceMatch, error) {
	output, err := c.client.SearchFaces(ctx, &rekognition.SearchFacesInput{
		CollectionId:       aws.String(collectionID),
		FaceId:             aws.String(faceID),
		MaxFaces:           aws.Int32(maxFaces),
		FaceMatchThreshold: aws.Float32(faceMatchThreshold),
	})
	if err != nil {
		return nil, err
	}
	return output.FaceMatches, nil
}

func (c *rekognitionClientImpl) ListCollections(ctx context.Context, maxResults int32) ([]string, error) {
	var ids []string
	paginator := rekognition.NewListCollectionsPaginator(c.client, &rekognition.ListCollectionsInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		ids = append(ids, output.CollectionIds...)
	}
	return ids, nil
}

func (c *rekognitionClientImpl) CreateCollection(ctx context.Context, collectionID string) error {
	_, err := c.client.CreateCollection(ctx, &rekognition.CreateCollectionInput{
		CollectionId: aws.String(collectionID),
	})
	return err
}

func (c *rekognitionClientImpl) DeleteCollection(ctx context.Context, collectionID string) error {
	_, err := c.client.DeleteCollection(ctx, &rekognition.DeleteCollectionInput{
		CollectionId: aws.String(collectionID),
	})
	return err
}

func (c *rekognitionClientImpl) DeleteFaces(ctx context.Context, collectionID string, faceIDs []string) error {
	_, err := c.client.DeleteFaces(ctx, &rekognition.DeleteFacesInput{
		CollectionId: aws.String(collectionID),
		FaceIds:      faceIDs,
	})
	return err
}

func (c *rekognitionClientImpl) ListFaces(ctx context.Context, collectionID string, maxResults int32) ([]types.Face, error) {
	var faces []types.Face
	paginator := rekognition.NewListFacesPaginator(c.client, &rekognition.ListFacesInput{
		CollectionId: aws.String(collectionID),
		MaxResults:   aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		faces = append(faces, output.Faces...)
	}
	return faces, nil
}
