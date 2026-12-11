package aws

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/xray"
	"github.com/aws/aws-sdk-go-v2/service/xray/types"
)

// XRayClient defines the interface for X-Ray operations
type XRayClient interface {
	PutTraceSegments(ctx context.Context, segments []string) (*xray.PutTraceSegmentsOutput, error)
	GetTraceSummaries(ctx context.Context, startTime, endTime int64) ([]types.TraceSummary, error)
	GetServiceGraph(ctx context.Context, startTime, endTime int64) (*xray.GetServiceGraphOutput, error)
	GetTraceGraph(ctx context.Context, traceIds []string) (*xray.GetTraceGraphOutput, error)
	BatchGetTraces(ctx context.Context, traceIds []string) ([]types.Trace, error)
	GetGroups(ctx context.Context) ([]types.GroupSummary, error)
	GetSamplingRules(ctx context.Context) ([]types.SamplingRuleRecord, error)
	PutTelemetryRecords(ctx context.Context, records []types.TelemetryRecord) (*xray.PutTelemetryRecordsOutput, error)
}

// xrayClientImpl implements XRayClient using AWS SDK v2
type xrayClientImpl struct {
	client *xray.Client
}

// NewXRayClient creates a new X-Ray client
func NewXRayClient(cfg aws.Config) XRayClient {
	return &xrayClientImpl{
		client: xray.NewFromConfig(cfg),
	}
}

func (c *xrayClientImpl) PutTraceSegments(ctx context.Context, segments []string) (*xray.PutTraceSegmentsOutput, error) {
	return c.client.PutTraceSegments(ctx, &xray.PutTraceSegmentsInput{
		TraceSegmentDocuments: segments,
	})
}

func (c *xrayClientImpl) GetTraceSummaries(ctx context.Context, startTime, endTime int64) ([]types.TraceSummary, error) {
	var summaries []types.TraceSummary
	paginator := xray.NewGetTraceSummariesPaginator(c.client, &xray.GetTraceSummariesInput{
		StartTime: aws.Time(time.UnixMilli(startTime)),
		EndTime:   aws.Time(time.UnixMilli(endTime)),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		summaries = append(summaries, output.TraceSummaries...)
	}
	return summaries, nil
}

func (c *xrayClientImpl) GetServiceGraph(ctx context.Context, startTime, endTime int64) (*xray.GetServiceGraphOutput, error) {
	return c.client.GetServiceGraph(ctx, &xray.GetServiceGraphInput{
		StartTime: aws.Time(time.UnixMilli(startTime)),
		EndTime:   aws.Time(time.UnixMilli(endTime)),
	})
}

func (c *xrayClientImpl) GetTraceGraph(ctx context.Context, traceIds []string) (*xray.GetTraceGraphOutput, error) {
	return c.client.GetTraceGraph(ctx, &xray.GetTraceGraphInput{
		TraceIds: traceIds,
	})
}

func (c *xrayClientImpl) BatchGetTraces(ctx context.Context, traceIds []string) ([]types.Trace, error) {
	var traces []types.Trace
	paginator := xray.NewBatchGetTracesPaginator(c.client, &xray.BatchGetTracesInput{
		TraceIds: traceIds,
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		traces = append(traces, output.Traces...)
	}
	return traces, nil
}

func (c *xrayClientImpl) GetGroups(ctx context.Context) ([]types.GroupSummary, error) {
	output, err := c.client.GetGroups(ctx, &xray.GetGroupsInput{})
	if err != nil {
		return nil, err
	}
	return output.Groups, nil
}

func (c *xrayClientImpl) GetSamplingRules(ctx context.Context) ([]types.SamplingRuleRecord, error) {
	output, err := c.client.GetSamplingRules(ctx, &xray.GetSamplingRulesInput{})
	if err != nil {
		return nil, err
	}
	return output.SamplingRuleRecords, nil
}

func (c *xrayClientImpl) PutTelemetryRecords(ctx context.Context, records []types.TelemetryRecord) (*xray.PutTelemetryRecordsOutput, error) {
	return c.client.PutTelemetryRecords(ctx, &xray.PutTelemetryRecordsInput{
		TelemetryRecords: records,
	})
}