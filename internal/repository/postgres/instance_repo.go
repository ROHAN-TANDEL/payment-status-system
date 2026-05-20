package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rohantandel/status-workflow-engine/internal/domain"
)

// WorkflowInstanceRepo implements WorkflowInstanceRepository using PostgreSQL.
type WorkflowInstanceRepo struct {
	pool *pgxpool.Pool
}

// NewWorkflowInstanceRepo creates a new WorkflowInstanceRepo.
func NewWorkflowInstanceRepo(pool *pgxpool.Pool) *WorkflowInstanceRepo {
	return &WorkflowInstanceRepo{pool: pool}
}

func (r *WorkflowInstanceRepo) SaveInstance(ctx context.Context, instance *domain.WorkflowInstance) error {
	// TODO: Implement PostgreSQL persistence
	return fmt.Errorf("not implemented")
}

func (r *WorkflowInstanceRepo) GetInstance(ctx context.Context, id domain.WorkflowID) (*domain.WorkflowInstance, error) {
	// TODO: Implement PostgreSQL retrieval
	return nil, fmt.Errorf("not implemented")
}

func (r *WorkflowInstanceRepo) UpdateCurrentStatus(ctx context.Context, id domain.WorkflowID, status domain.StatusID) error {
	// TODO: Implement PostgreSQL update
	return fmt.Errorf("not implemented")
}

func (r *WorkflowInstanceRepo) UpdateMetadata(ctx context.Context, id domain.WorkflowID, statusID domain.StatusID, metadata *domain.StatusMetadataState) error {
	// TODO: Implement PostgreSQL update
	return fmt.Errorf("not implemented")
}

func (r *WorkflowInstanceRepo) CountItemsAtStatus(ctx context.Context, id domain.WorkflowID, statusID domain.StatusID) (int, error) {
	// TODO: Implement PostgreSQL count
	return 0, fmt.Errorf("not implemented")
}

func (r *WorkflowInstanceRepo) DeleteInstance(ctx context.Context, id domain.WorkflowID) error {
	// TODO: Implement PostgreSQL deletion
	return fmt.Errorf("not implemented")
}
