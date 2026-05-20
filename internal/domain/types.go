package domain

import "time"

// StatusID uniquely identifies a status within a workflow.
type StatusID string

// RoleID identifies a role.
type RoleID string

// HookID uniquely identifies a registered hook.
type HookID string

// TemplateID uniquely identifies a flow template.
type TemplateID string

// WorkflowID uniquely identifies a workflow instance.
type WorkflowID string

// ActorID identifies the user or system performing an action.
type ActorID string

// SystemActor is the built-in actor used for auto-move transitions.
const SystemActor ActorID = "system"

// TransitionDirection represents the direction of a status transition.
type TransitionDirection int

const (
	Forward TransitionDirection = iota
	Backward
)

// VisibilityLevel defines the access level for visibility permissions.
type VisibilityLevel int

const (
	ViewOnly VisibilityLevel = iota
	Edit
)

// HookEvent defines the workflow events that can trigger hooks.
type HookEvent int

const (
	OnTransition HookEvent = iota
	OnLock
	OnSkip
	OnUnlock
	OnAutoMove
	OnReject
)

// HookExecutionMode defines whether a hook runs synchronously or asynchronously.
type HookExecutionMode int

const (
	Synchronous HookExecutionMode = iota
	Asynchronous
)

// TransitionRecord captures a single transition event.
type TransitionRecord struct {
	ID           string
	WorkflowID   WorkflowID
	SourceStatus StatusID
	TargetStatus StatusID
	Actor        ActorID
	Direction    TransitionDirection
	Timestamp    time.Time
	EventType    string // "manual", "auto_actioned", "skip", "reject"
	Context      map[string]string
}
