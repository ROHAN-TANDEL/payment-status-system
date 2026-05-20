package service

import (
	"github.com/rohantandel/status-workflow-engine/internal/domain"
	"github.com/rohantandel/status-workflow-engine/internal/repository"
)

// Engine is the primary workflow engine service.
type Engine struct {
	configRepo   repository.WorkflowConfigRepository
	instanceRepo repository.WorkflowInstanceRepository
	historyRepo  repository.TransitionHistoryRepository
}

// EngineOptions contains the dependencies for engine initialization.
type EngineOptions struct {
	ConfigRepo   repository.WorkflowConfigRepository
	InstanceRepo repository.WorkflowInstanceRepository
	HistoryRepo  repository.TransitionHistoryRepository
}

// NewEngine creates a new workflow engine with the provided repositories.
func NewEngine(opts EngineOptions) (*Engine, error) {
	if opts.ConfigRepo == nil {
		return nil, domain.NewWorkflowError(domain.ErrMissingRepository, "WorkflowConfigRepository is required")
	}
	if opts.InstanceRepo == nil {
		return nil, domain.NewWorkflowError(domain.ErrMissingRepository, "WorkflowInstanceRepository is required")
	}
	if opts.HistoryRepo == nil {
		return nil, domain.NewWorkflowError(domain.ErrMissingRepository, "TransitionHistoryRepository is required")
	}

	return &Engine{
		configRepo:   opts.ConfigRepo,
		instanceRepo: opts.InstanceRepo,
		historyRepo:  opts.HistoryRepo,
	}, nil
}
