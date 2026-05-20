package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rohantandel/status-workflow-engine/internal/domain"
)

// TransitionHistoryRepo implements TransitionHistoryRepository using PostgreSQL.
type TransitionHistoryRepo struct {
	pool *pgxpool.Pool
}

// NewTransitionHistoryRepo creates a new TransitionHistoryRepo.
func NewTransitionHistoryRepo(pool *pgxpool.Pool) *TransitionHistoryRepo {
	return &TransitionHistoryRepo{pool: pool}
}

func (r *TransitionHistoryRepo) RecordTransition(ctx context.Context, record *domain.TransitionRecord) error {
	// TODO: Implement PostgreSQL persistence
	return fmt.Errorf("not implemented")
}

func (r *TransitionHistoryRepo) GetHistory(ctx context.Context, workflowID domain.WorkflowID) ([]*domain.TransitionRecord, error) {
	// TODO: Implement PostgreSQL retrieval
	return nil, fmt.Errorf("not implemented")
}

func (r *TransitionHistoryRepo) GetHistoryForStatus(ctx context.Context, workflowID domain.WorkflowID, statusID domain.StatusID) ([]*domain.TransitionRecord, error) {
	// TODO: Implement PostgreSQL retrieval
	return nil, fmt.Errorf("not implemented")
}
