package repository

import (
	"context"

	"github.com/rohantandel/status-workflow-engine/internal/domain"
)

// WorkflowConfigRepository persists and retrieves workflow configurations.
type WorkflowConfigRepository interface {
	SaveConfig(ctx context.Context, config *domain.WorkflowConfig) error
	GetConfig(ctx context.Context, id domain.WorkflowID) (*domain.WorkflowConfig, error)
	DeleteConfig(ctx context.Context, id domain.WorkflowID) error

	// Template operations
	SaveTemplate(ctx context.Context, template *domain.FlowTemplate) error
	GetTemplate(ctx context.Context, id domain.TemplateID) (*domain.FlowTemplate, error)
	GetTemplateByName(ctx context.Context, name string) (*domain.FlowTemplate, error)
	ListTemplates(ctx context.Context) ([]*domain.FlowTemplate, error)
	DeleteTemplate(ctx context.Context, id domain.TemplateID) error
}

// WorkflowInstanceRepository persists and retrieves workflow instance state.
type WorkflowInstanceRepository interface {
	SaveInstance(ctx context.Context, instance *domain.WorkflowInstance) error
	GetInstance(ctx context.Context, id domain.WorkflowID) (*domain.WorkflowInstance, error)
	UpdateCurrentStatus(ctx context.Context, id domain.WorkflowID, status domain.StatusID) error
	UpdateMetadata(ctx context.Context, id domain.WorkflowID, statusID domain.StatusID, metadata *domain.StatusMetadataState) error
	CountItemsAtStatus(ctx context.Context, id domain.WorkflowID, statusID domain.StatusID) (int, error)
	DeleteInstance(ctx context.Context, id domain.WorkflowID) error
}

// TransitionHistoryRepository persists and retrieves transition history.
type TransitionHistoryRepository interface {
	RecordTransition(ctx context.Context, record *domain.TransitionRecord) error
	GetHistory(ctx context.Context, workflowID domain.WorkflowID) ([]*domain.TransitionRecord, error)
	GetHistoryForStatus(ctx context.Context, workflowID domain.WorkflowID, statusID domain.StatusID) ([]*domain.TransitionRecord, error)
}
