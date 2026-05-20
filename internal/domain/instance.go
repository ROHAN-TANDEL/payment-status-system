package domain

import (
	"sync"
	"time"
)

// WorkflowInstance represents a running workflow.
type WorkflowInstance struct {
	mu             sync.RWMutex
	ID             WorkflowID
	ConfigID       WorkflowID
	CurrentStatus  StatusID
	StatusMetadata map[StatusID]*StatusMetadataState
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Lock acquires the write lock on the workflow instance.
func (w *WorkflowInstance) Lock() {
	w.mu.Lock()
}

// Unlock releases the write lock on the workflow instance.
func (w *WorkflowInstance) Unlock() {
	w.mu.Unlock()
}

// RLock acquires the read lock on the workflow instance.
func (w *WorkflowInstance) RLock() {
	w.mu.RLock()
}

// RUnlock releases the read lock on the workflow instance.
func (w *WorkflowInstance) RUnlock() {
	w.mu.RUnlock()
}

// StatusMetadataState tracks the operational state of a status.
type StatusMetadataState struct {
	IsSkipped            bool
	IsAutoActioned       bool
	IsDisabled           bool
	IsLocked             bool
	IsDisabledForUseCase bool
	UseCaseID            string
	SkippedAt            *time.Time
	AutoActionedAt       *time.Time
	DisabledAt           *time.Time
	LockedAt             *time.Time
	DisabledForUseCaseAt *time.Time
}

// NewStatusMetadataState creates a new metadata state with all fields initialized to false.
func NewStatusMetadataState() *StatusMetadataState {
	return &StatusMetadataState{}
}
