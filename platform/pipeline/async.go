package pipeline

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

// PipelineStage represents a stage in the processing pipeline
type PipelineStage interface {
	Name() string
	Process(ctx context.Context, input interface{}) (interface{}, error)
}

// Pipeline orchestrates multiple stages in sequence
type Pipeline struct {
	stages      []PipelineStage
	workers     int
	inputCh     chan *PipelineMessage
	outputCh    chan *PipelineMessage
	stats       PipelineStats
	wg          sync.WaitGroup
	closed      atomic.Bool
	mu          sync.Mutex
}

// PipelineMessage wraps data flowing through the pipeline
type PipelineMessage struct {
	ID        string
	Data      interface{}
	Metadata  map[string]string
	Timestamp time.Time
	Errors    []error
	ctx       context.Context
	cancel    context.CancelFunc
}

// PipelineStats tracks pipeline performance
type PipelineStats struct {
	mu            sync.RWMutex
	MessagesIn    atomic.Int64
	MessagesOut   atomic.Int64
	MessagesError atomic.Int64
	StageStats    map[string]*StageStat
	TotalLatency  atomic.Int64
}

type StageStat struct {
	Count       atomic.Int64
	Errors      atomic.Int64
	TotalLatency atomic.Int64
	AvgLatency  time.Duration
}

func (s *PipelineStats) RecordStage(stage string, latency time.Duration, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.StageStats == nil {
		s.StageStats = make(map[string]*StageStat)
	}

	stat := s.StageStats[stage]
	if stat == nil {
		stat = &StageStat{}
		s.StageStats[stage] = stat
	}

	stat.Count.Add(1)
	stat.TotalLatency.Add(int64(latency))
	if err != nil {
		stat.Errors.Add(1)
	}
}

func (s *PipelineStats) RecordIn()   { s.MessagesIn.Add(1) }
func (s *PipelineStats) RecordOut()  { s.MessagesOut.Add(1) }
func (s *PipelineStats) RecordError() { s.MessagesError.Add(1) }
func (s *PipelineStats) RecordLatency(latency time.Duration) { s.TotalLatency.Add(int64(latency)) }

// NewPipeline creates a new processing pipeline
func NewPipeline(stages []PipelineStage, workers int, bufferSize int) *Pipeline {
	if workers <= 0 {
		workers = 10
	}
	if bufferSize <= 0 {
		bufferSize = workers * 10
	}

	p := &Pipeline{
		stages:   stages,
		workers:  workers,
		inputCh:  make(chan *PipelineMessage, bufferSize),
		outputCh: make(chan *PipelineMessage, bufferSize),
		stats: PipelineStats{
			StageStats: make(map[string]*StageStat),
		},
	}

	// Start workers
	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}

	return p
}

// Submit submits a message to the pipeline
func (p *Pipeline) Submit(ctx context.Context, data interface{}, metadata map[string]string) error {
	if p.closed.Load() {
		return fmt.Errorf("pipeline closed")
	}

	msgCtx, cancel := context.WithCancel(ctx)
	msg := &PipelineMessage{
		ID:        fmt.Sprintf("%d-%d", time.Now().UnixNano(), rand.Int63()),
		Data:      data,
		Metadata:  metadata,
		Timestamp: time.Now(),
		ctx:       msgCtx,
		cancel:    cancel,
	}

	select {
	case p.inputCh <- msg:
		p.stats.RecordIn()
		return nil
	case <-ctx.Done():
		cancel()
		return ctx.Err()
	}
}

// SubmitAsync submits and returns a channel for the result
func (p *Pipeline) SubmitAsync(ctx context.Context, data interface{}, metadata map[string]string) (<-chan *PipelineMessage, error) {
	if p.closed.Load() {
		return nil, fmt.Errorf("pipeline closed")
	}

	msgCtx, cancel := context.WithCancel(ctx)
	msg := &PipelineMessage{
		ID:        fmt.Sprintf("%d-%d", time.Now().UnixNano(), rand.Int63()),
		Data:      data,
		Metadata:  metadata,
		Timestamp: time.Now(),
		ctx:       msgCtx,
		cancel:    cancel,
	}

	resultCh := make(chan *PipelineMessage, 1)

	// Wrap to capture result
	wrappedCtx, wrappedCancel := context.WithCancel(ctx)
	wrappedMsg := &PipelineMessage{
		ID:        msg.ID,
		Data:      msg.Data,
		Metadata:  msg.Metadata,
		Timestamp: msg.Timestamp,
		ctx:       wrappedCtx,
		cancel:    func() {
			cancel()
			wrappedCancel()
		},
	}

	select {
	case p.inputCh <- wrappedMsg:
		p.stats.RecordIn()
		go func() {
			select {
			case result := <-p.outputCh:
				if result.ID == msg.ID {
					resultCh <- result
				}
			case <-ctx.Done():
			}
			close(resultCh)
		}()
		return resultCh, nil
	case <-ctx.Done():
		cancel()
		return nil, ctx.Err()
	}
}

func (p *Pipeline) worker(id int) {
	defer p.wg.Done()

	for msg := range p.inputCh {
		if p.closed.Load() {
			msg.cancel()
			continue
		}

		start := time.Now()
		var currentData interface{} = msg.Data
		var err error

		// Process through all stages
		for _, stage := range p.stages {
			if msg.ctx.Err() != nil {
				err = msg.ctx.Err()
				break
			}

			stageStart := time.Now()
			currentData, err = stage.Process(msg.ctx, currentData)
			p.stats.RecordStage(stage.Name(), time.Since(stageStart), err)

			if err != nil {
				msg.Errors = append(msg.Errors, fmt.Errorf("%s: %w", stage.Name(), err))
				break
			}
		}

		totalLatency := time.Since(start)
		p.stats.RecordLatency(totalLatency)

		if err != nil {
			p.stats.RecordError()
			msg.Errors = append(msg.Errors, fmt.Errorf("pipeline: %w", err))
		} else {
			p.stats.RecordOut()
			msg.Data = currentData
		}

		select {
		case p.outputCh <- msg:
		case <-msg.ctx.Done():
		}
	}
}

// Output returns the output channel
func (p *Pipeline) Output() <-chan *PipelineMessage {
	return p.outputCh
}

// Close closes the pipeline
func (p *Pipeline) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed.CompareAndSwap(false, true) {
		close(p.inputCh)
		p.wg.Wait()
		close(p.outputCh)
	}
	return nil
}

// GetStats returns pipeline statistics
func (p *Pipeline) GetStats() (in, out, errors int64, avgLatency time.Duration, stageStats map[string]*StageStat) {
	in = p.stats.MessagesIn.Load()
	out = p.stats.MessagesOut.Load()
	errors = p.stats.MessagesError.Load()

	totalLatency := p.stats.TotalLatency.Load()
	if out > 0 {
		avgLatency = time.Duration(totalLatency / out)
	}

	p.stats.mu.RLock()
	defer p.stats.mu.RUnlock()
	stageStats = make(map[string]*StageStat, len(p.stats.StageStats))
	for k, v := range p.stats.StageStats {
		if v != nil {
			copied := &StageStat{}
			copied.Count.Store(v.Count.Load())
			copied.Errors.Store(v.Errors.Load())
			copied.TotalLatency.Store(v.TotalLatency.Load())
			if v.Count.Load() > 0 {
				copied.AvgLatency = time.Duration(v.TotalLatency.Load() / v.Count.Load())
			}
			stageStats[k] = copied
		}
	}

	return
}

// FanOutPipeline splits input to multiple parallel pipelines
type FanOutPipeline struct {
	pipelines []*Pipeline
	inputCh   chan *PipelineMessage
	wg        sync.WaitGroup
	closed    atomic.Bool
}

func NewFanOutPipeline(pipelines []*Pipeline, workers int) *FanOutPipeline {
	f := &FanOutPipeline{
		pipelines: pipelines,
		inputCh:   make(chan *PipelineMessage, workers*10),
	}

	for i := 0; i < workers; i++ {
		f.wg.Add(1)
		go f.dispatcher()
	}

	return f
}

func (f *FanOutPipeline) dispatcher() {
	defer f.wg.Done()

	for msg := range f.inputCh {
		if f.closed.Load() {
			return
		}

		for _, p := range f.pipelines {
			// Clone message for each pipeline
			clonedMsg := &PipelineMessage{
				ID:        msg.ID,
				Data:      msg.Data,
				Metadata:  msg.Metadata,
				Timestamp: msg.Timestamp,
				ctx:       msg.ctx,
			}

			select {
			case p.inputCh <- clonedMsg:
			case <-msg.ctx.Done():
			}
		}
	}
}

func (f *FanOutPipeline) Submit(ctx context.Context, data interface{}, metadata map[string]string) error {
	if f.closed.Load() {
		return fmt.Errorf("fan-out pipeline closed")
	}

	msg := &PipelineMessage{
		ID:        fmt.Sprintf("%d-%d", time.Now().UnixNano(), rand.Int63()),
		Data:      data,
		Metadata:  metadata,
		Timestamp: time.Now(),
		ctx:       ctx,
	}

	select {
	case f.inputCh <- msg:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (f *FanOutPipeline) Close() error {
	if f.closed.CompareAndSwap(false, true) {
		close(f.inputCh)
		f.wg.Wait()
		for _, p := range f.pipelines {
			p.Close()
		}
	}
	return nil
}

// FanInPipeline merges multiple input channels into one
type FanInPipeline struct {
	outputCh chan *PipelineMessage
	wg       sync.WaitGroup
	closed   atomic.Bool
}

func NewFanInPipeline(inputs []<-chan *PipelineMessage) *FanInPipeline {
	f := &FanInPipeline{
		outputCh: make(chan *PipelineMessage, len(inputs)*10),
	}

	for _, in := range inputs {
		f.wg.Add(1)
		go func(ch <-chan *PipelineMessage) {
			defer f.wg.Done()
			for msg := range ch {
				if f.closed.Load() {
					return
				}
				select {
				case f.outputCh <- msg:
				case <-msg.ctx.Done():
				}
			}
		}(in)
	}

	return f
}

func (f *FanInPipeline) Output() <-chan *PipelineMessage {
	return f.outputCh
}

func (f *FanInPipeline) Close() error {
	if f.closed.CompareAndSwap(false, true) {
		f.wg.Wait()
		close(f.outputCh)
	}
	return nil
}

// AsyncProcessor provides fire-and-forget async processing
type AsyncProcessor struct {
	workerPool *PipelineWorkerPool
	handler    func(ctx context.Context, data interface{}) error
	stats      AsyncStats
	wg         sync.WaitGroup
	closed     atomic.Bool
}

// PipelineWorkerPool is a simple worker pool for the pipeline package
type PipelineWorkerPool struct {
	workers    int
	taskQueue  chan func()
	wg         sync.WaitGroup
	closed     atomic.Bool
}

func NewPipelineWorkerPool(workers, queueSize int) *PipelineWorkerPool {
	if workers <= 0 {
		workers = 100
	}
	if queueSize <= 0 {
		queueSize = workers * 10
	}

	wp := &PipelineWorkerPool{
		workers:   workers,
		taskQueue: make(chan func(), queueSize),
	}

	for i := 0; i < workers; i++ {
		wp.wg.Add(1)
		go func() {
			defer wp.wg.Done()
			for task := range wp.taskQueue {
				task()
			}
		}()
	}
	return wp
}

func (wp *PipelineWorkerPool) Submit(task func()) bool {
	if wp.closed.Load() {
		return false
	}
	select {
	case wp.taskQueue <- task:
		return true
	default:
		return false
	}
}

func (wp *PipelineWorkerPool) SubmitWait(ctx context.Context, task func()) error {
	if wp.closed.Load() {
		return fmt.Errorf("worker pool closed")
	}
	select {
	case wp.taskQueue <- task:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (wp *PipelineWorkerPool) Close() {
	if wp.closed.CompareAndSwap(false, true) {
		close(wp.taskQueue)
		wp.wg.Wait()
	}
}

type AsyncStats struct {
	Submitted   atomic.Int64
	Completed   atomic.Int64
	Failed      atomic.Int64
	QueueDepth  atomic.Int64
}

func (s *AsyncStats) RecordSubmit()   { s.Submitted.Add(1); s.QueueDepth.Add(1) }
func (s *AsyncStats) RecordComplete() { s.Completed.Add(1); s.QueueDepth.Add(-1) }
func (s *AsyncStats) RecordFail()     { s.Failed.Add(1); s.QueueDepth.Add(-1) }

// NewAsyncProcessor creates a new async processor
func NewAsyncProcessor(workers, queueSize int, handler func(ctx context.Context, data interface{}) error) *AsyncProcessor {
	if workers <= 0 {
		workers = 100
	}
	if queueSize <= 0 {
		queueSize = workers * 10
	}

	return &AsyncProcessor{
		workerPool: NewPipelineWorkerPool(workers, queueSize),
		handler:    handler,
	}
}

// Submit submits work for async processing
func (ap *AsyncProcessor) Submit(ctx context.Context, data interface{}) error {
	if ap.closed.Load() {
		return fmt.Errorf("processor closed")
	}

	ap.stats.RecordSubmit()
	ap.wg.Add(1)

	err := ap.workerPool.SubmitWait(ctx, func() {
		defer ap.wg.Done()
		ap.stats.QueueDepth.Add(-1)

		err := ap.handler(ctx, data)
		if err != nil {
			ap.stats.RecordFail()
		} else {
			ap.stats.RecordComplete()
		}
	})

	if err != nil {
		ap.wg.Done()
		ap.stats.QueueDepth.Add(-1)
		return err
	}

	return nil
}

// SubmitAndWait submits and waits for completion
func (ap *AsyncProcessor) SubmitAndWait(ctx context.Context, data interface{}) error {
	errCh := make(chan error, 1)

	err := ap.Submit(ctx, data)
	if err != nil {
		return err
	}

	go func() {
		ap.wg.Wait()
		close(errCh)
	}()

	select {
	case <-errCh:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// GetStats returns async processor statistics
func (ap *AsyncProcessor) GetStats() (submitted, completed, failed int64, queueDepth int64) {
	return ap.stats.Submitted.Load(), ap.stats.Completed.Load(), ap.stats.Failed.Load(), ap.stats.QueueDepth.Load()
}

// Close closes the async processor
func (ap *AsyncProcessor) Close() error {
	if ap.closed.CompareAndSwap(false, true) {
		ap.workerPool.Close()
		ap.wg.Wait()
	}
	return nil
}

// SagaOrchestrator manages distributed transactions with compensation
type SagaOrchestrator struct {
	steps     []SagaStep
	compensate []SagaStep
	stats      SagaStats
	mu         sync.Mutex
}

type SagaStep struct {
	Name        string
	Execute     func(ctx context.Context, data interface{}) (interface{}, error)
	Compensate  func(ctx context.Context, data interface{}) error
}

type SagaStats struct {
	Executed   atomic.Int64
	Compensated atomic.Int64
	Failed     atomic.Int64
}

func (s *SagaStats) RecordExecute()  { s.Executed.Add(1) }
func (s *SagaStats) RecordCompensate() { s.Compensated.Add(1) }
func (s *SagaStats) RecordFail()     { s.Failed.Add(1) }

// NewSagaOrchestrator creates a new saga orchestrator
func NewSagaOrchestrator(steps []SagaStep) *SagaOrchestrator {
	compensate := make([]SagaStep, len(steps))
	for i, step := range steps {
		compensate[len(steps)-1-i] = step
	}

	return &SagaOrchestrator{
		steps:      steps,
		compensate: compensate,
	}
}

// Execute executes the saga
func (so *SagaOrchestrator) Execute(ctx context.Context, data interface{}) (interface{}, error) {
	var currentData = data
	executedSteps := make([]SagaStep, 0, len(so.steps))

	for _, step := range so.steps {
		so.stats.RecordExecute()
		result, err := step.Execute(ctx, currentData)
		if err != nil {
			// Compensate in reverse order
			for _, compStep := range executedSteps {
				if compStep.Compensate != nil {
					compErr := compStep.Compensate(ctx, currentData)
					if compErr != nil {
						// Log compensation failure
					}
					so.stats.RecordCompensate()
				}
			}
			so.stats.RecordFail()
			return nil, fmt.Errorf("%s: %w", step.Name, err)
		}
		currentData = result
		executedSteps = append(executedSteps, step)
	}

	return currentData, nil
}

// GetStats returns saga statistics
func (so *SagaOrchestrator) GetStats() (executed, compensated, failed int64) {
	return so.stats.Executed.Load(), so.stats.Compensated.Load(), so.stats.Failed.Load()
}