package postgres

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repositories holds all PostgreSQL repository implementations.
type Repositories struct {
	Config     *WorkflowConfigRepo
	Instance   *WorkflowInstanceRepo
	History    *TransitionHistoryRepo
}

// NewRepositories creates all PostgreSQL repository implementations.
func NewRepositories(pool *pgxpool.Pool) *Repositories {
	return &Repositories{
		Config:   NewWorkflowConfigRepo(pool),
		Instance: NewWorkflowInstanceRepo(pool),
		History:  NewTransitionHistoryRepo(pool),
	}
}
