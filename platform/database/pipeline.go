package database

import (
	"context"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Pipeline provides batch query execution for eliminating N+1 problems
type Pipeline struct {
	db      *pgxpool.Pool
	queries []PipelineQuery
	mu      sync.Mutex
}

type PipelineQuery struct {
	Query  string
	Args   []interface{}
	Result chan PipelineResult
}

type PipelineResult struct {
	Rows pgx.Rows
	Err  error
}

func NewPipeline(db *pgxpool.Pool) *Pipeline {
	return &Pipeline{db: db}
}

// Add queues a query to the pipeline and returns a channel for the result
func (p *Pipeline) Add(query string, args []interface{}) <-chan PipelineResult {
	resultCh := make(chan PipelineResult, 1)
	p.mu.Lock()
	p.queries = append(p.queries, PipelineQuery{
		Query:  query,
		Args:   args,
		Result: resultCh,
	})
	p.mu.Unlock()
	return resultCh
}

// Execute runs all queued queries in a single batch
func (p *Pipeline) Execute(ctx context.Context) error {
	p.mu.Lock()
	if len(p.queries) == 0 {
		p.mu.Unlock()
		return nil
	}
	queries := p.queries
	p.queries = nil
	p.mu.Unlock()

	batch := &pgx.Batch{}
	for _, q := range queries {
		batch.Queue(q.Query, q.Args...)
	}

	br := p.db.SendBatch(ctx, batch)
	defer br.Close()

	for _, q := range queries {
		rows, err := br.Query()
		if err != nil {
			q.Result <- PipelineResult{Err: err}
			continue
		}
		q.Result <- PipelineResult{Rows: rows}
	}

	return br.Close()
}
