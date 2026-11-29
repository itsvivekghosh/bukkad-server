package saga

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bhukkad/platform-go/v2/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SagaState string

const (
	SagaStatePending    SagaState = "PENDING"
	SagaStateRunning    SagaState = "RUNNING"
	SagaStateCompleted  SagaState = "COMPLETED"
	SagaStateCompensating SagaState = "COMPENSATING"
	SagaStateFailed     SagaState = "FAILED"
	SagaStateCompletedWithCompensation SagaState = "COMPLETED_WITH_COMPENSATION"
)

type SagaStep struct {
	Name         string          `json:"name"`
	Execute      func(ctx context.Context, data json.RawMessage) (json.RawMessage, error)
	Compensate   func(ctx context.Context, data json.RawMessage) error
}

type SagaDefinition struct {
	Name  string
	Steps []SagaStep
}

type SagaInstance struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	SagaName    string          `json:"saga_name" db:"saga_name"`
	State       SagaState       `json:"state" db:"state"`
	CurrentStep int             `json:"current_step" db:"current_step"`
	Payload     json.RawMessage `json:"payload" db:"payload"`
	StepOutputs json.RawMessage `json:"step_outputs" db:"step_outputs"`
	Error       string          `json:"error,omitempty" db:"error"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
	CompletedAt *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
}

type SagaRepository struct {
	db *pgxpool.Pool
}

func NewSagaRepository(db *database.Pool) *SagaRepository {
	return &SagaRepository{db: db.Pool}
}

func (r *SagaRepository) Create(ctx context.Context, instance *SagaInstance) error {
	if instance.ID == uuid.Nil {
		instance.ID = uuid.New()
	}
	instance.CreatedAt = time.Now().UTC()
	instance.UpdatedAt = time.Now().UTC()
	instance.State = SagaStatePending
	instance.CurrentStep = 0

	if instance.StepOutputs == nil {
		instance.StepOutputs = json.RawMessage("[]")
	}

	query := `
		INSERT INTO saga_instances (id, saga_name, state, current_step, payload, step_outputs, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.Exec(ctx, query,
		instance.ID,
		instance.SagaName,
		instance.State,
		instance.CurrentStep,
		instance.Payload,
		instance.StepOutputs,
		instance.CreatedAt,
		instance.UpdatedAt,
	)
	return err
}

func (r *SagaRepository) Get(ctx context.Context, id uuid.UUID) (*SagaInstance, error) {
	query := `
		SELECT id, saga_name, state, current_step, payload, step_outputs, error, created_at, updated_at, completed_at
		FROM saga_instances WHERE id = $1
	`
	var instance SagaInstance
	err := r.db.QueryRow(ctx, query, id).Scan(
		&instance.ID,
		&instance.SagaName,
		&instance.State,
		&instance.CurrentStep,
		&instance.Payload,
		&instance.StepOutputs,
		&instance.Error,
		&instance.CreatedAt,
		&instance.UpdatedAt,
		&instance.CompletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &instance, nil
}

func (r *SagaRepository) Update(ctx context.Context, instance *SagaInstance) error {
	instance.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE saga_instances
		SET state = $2, current_step = $3, payload = $4, step_outputs = $5, error = $6, updated_at = $7, completed_at = $8
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		instance.ID,
		instance.State,
		instance.CurrentStep,
		instance.Payload,
		instance.StepOutputs,
		instance.Error,
		instance.UpdatedAt,
		instance.CompletedAt,
	)
	return err
}

func (r *SagaRepository) GetPending(ctx context.Context, limit int) ([]*SagaInstance, error) {
	query := `
		SELECT id, saga_name, state, current_step, payload, step_outputs, error, created_at, updated_at, completed_at
		FROM saga_instances
		WHERE state IN ('PENDING', 'RUNNING', 'COMPENSATING')
		ORDER BY created_at ASC
		LIMIT $1
	`
	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var instances []*SagaInstance
	for rows.Next() {
		var instance SagaInstance
		err := rows.Scan(
			&instance.ID,
			&instance.SagaName,
			&instance.State,
			&instance.CurrentStep,
			&instance.Payload,
			&instance.StepOutputs,
			&instance.Error,
			&instance.CreatedAt,
			&instance.UpdatedAt,
			&instance.CompletedAt,
		)
		if err != nil {
			return nil, err
		}
		instances = append(instances, &instance)
	}
	return instances, rows.Err()
}

type SagaOrchestrator struct {
	repo       *SagaRepository
	definitions map[string]*SagaDefinition
}

func NewSagaOrchestrator(repo *SagaRepository) *SagaOrchestrator {
	return &SagaOrchestrator{
		repo:        repo,
		definitions: make(map[string]*SagaDefinition),
	}
}

func (o *SagaOrchestrator) Register(definition *SagaDefinition) {
	o.definitions[definition.Name] = definition
}

func (o *SagaOrchestrator) Start(ctx context.Context, sagaName string, payload json.RawMessage) (*SagaInstance, error) {
	_, ok := o.definitions[sagaName]
	if !ok {
		return nil, fmt.Errorf("saga definition not found: %s", sagaName)
	}

	instance := &SagaInstance{
		SagaName: sagaName,
		Payload:  payload,
	}
	err := o.repo.Create(ctx, instance)
	if err != nil {
		return nil, err
	}
	return instance, nil
}

func (o *SagaOrchestrator) Execute(ctx context.Context, instanceID uuid.UUID) error {
	instance, err := o.repo.Get(ctx, instanceID)
	if err != nil {
		return err
	}

	def, ok := o.definitions[instance.SagaName]
	if !ok {
		return fmt.Errorf("saga definition not found: %s", instance.SagaName)
	}

	if instance.State == SagaStateCompleted || instance.State == SagaStateFailed {
		return fmt.Errorf("saga already in terminal state: %s", instance.State)
	}

	instance.State = SagaStateRunning
	err = o.repo.Update(ctx, instance)
	if err != nil {
		return err
	}

	var stepOutputs []json.RawMessage
	if len(instance.StepOutputs) > 0 {
		err = json.Unmarshal(instance.StepOutputs, &stepOutputs)
		if err != nil {
			return err
		}
	}

	for i := instance.CurrentStep; i < len(def.Steps); i++ {
		step := def.Steps[i]
		instance.CurrentStep = i

		var input json.RawMessage
		if i == 0 {
			input = instance.Payload
		} else {
			input = stepOutputs[i-1]
		}

		output, err := step.Execute(ctx, input)
		if err != nil {
			instance.State = SagaStateCompensating
			instance.Error = err.Error()
			o.repo.Update(ctx, instance)
			return o.compensate(ctx, instance, def, stepOutputs[:i])
		}

		stepOutputs = append(stepOutputs, output)
		outputsJSON, _ := json.Marshal(stepOutputs)
		instance.StepOutputs = outputsJSON
		err = o.repo.Update(ctx, instance)
		if err != nil {
			return err
		}
	}

	instance.State = SagaStateCompleted
	now := time.Now().UTC()
	instance.CompletedAt = &now
	return o.repo.Update(ctx, instance)
}

func (o *SagaOrchestrator) compensate(ctx context.Context, instance *SagaInstance, def *SagaDefinition, stepOutputs []json.RawMessage) error {
	for i := len(stepOutputs) - 1; i >= 0; i-- {
		step := def.Steps[i]
		if step.Compensate != nil {
			err := step.Compensate(ctx, stepOutputs[i])
			if err != nil {
				return fmt.Errorf("compensation failed for step %s: %w", step.Name, err)
			}
		}
	}
	instance.State = SagaStateFailed
	return o.repo.Update(ctx, instance)
}

func (o *SagaOrchestrator) RetryFailed(ctx context.Context, limit int) error {
	instances, err := o.repo.GetPending(ctx, limit)
	if err != nil {
		return err
	}

	for _, instance := range instances {
		if instance.State == SagaStateFailed || instance.State == SagaStateCompensating {
			instance.State = SagaStatePending
			instance.Error = ""
			o.repo.Update(ctx, instance)
			o.Execute(ctx, instance.ID)
		}
	}
	return nil
}

func CreateSagaTable(ctx context.Context, db *pgxpool.Pool) error {
	query := `
		CREATE TABLE IF NOT EXISTS saga_instances (
			id UUID PRIMARY KEY,
			saga_name VARCHAR(255) NOT NULL,
			state VARCHAR(50) NOT NULL,
			current_step INT NOT NULL DEFAULT 0,
			payload JSONB NOT NULL,
			step_outputs JSONB NOT NULL DEFAULT '[]',
			error TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			completed_at TIMESTAMPTZ
		);
		CREATE INDEX IF NOT EXISTS idx_saga_state ON saga_instances (state);
		CREATE INDEX IF NOT EXISTS idx_saga_created ON saga_instances (created_at);
	`
	_, err := db.Exec(ctx, query)
	return err
}