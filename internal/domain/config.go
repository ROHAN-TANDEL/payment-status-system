package domain

import (
	"context"
	"time"
)

// StatusConfig defines the configuration for a single status.
type StatusConfig struct {
	ID               StatusID
	Position         int
	Role             RoleID
	Skippable        bool
	AutoMoveForward  bool
	AutoMoveBackward bool
	TransitionRules  map[RoleID]*TransitionRuleSet
	RejectionTarget  *StatusID // nil means default to previous
	RejectAllowed    bool      // defaults to true
	RejectRoles      []RoleID  // empty means all roles allowed
	Hooks            map[HookEvent][]*HookConfig
	Metadata         map[string]string // max 50 key-value pairs
}

// TransitionRuleSet defines which transitions are allowed for a role at a status.
type TransitionRuleSet struct {
	CanReject       bool
	CanMovePrevious bool
	CanMoveNext     bool
}

// DefaultTransitionRuleSet returns a rule set with all transitions enabled.
func DefaultTransitionRuleSet() *TransitionRuleSet {
	return &TransitionRuleSet{
		CanReject:       true,
		CanMovePrevious: true,
		CanMoveNext:     true,
	}
}

// HookConfig defines the configuration for a single hook.
type HookConfig struct {
	ID            HookID
	Event         HookEvent
	Handler       HookHandler
	HaltOnFailure bool // default: false
	Mode          HookExecutionMode
	Timeout       time.Duration // default: 30s
}

// HookHandler is the function signature for hook implementations.
type HookHandler func(ctx context.Context, event *HookEventContext) error

// HookEventContext provides context to hook functions.
type HookEventContext struct {
	SourceStatus StatusID
	TargetStatus StatusID
	Actor        ActorID
	Timestamp    time.Time
	Metadata     map[string]string
	Event        HookEvent
}

// VisibilityPermission grants a role access to a foreign status.
type VisibilityPermission struct {
	Role   RoleID
	Status StatusID
	Level  VisibilityLevel
}

// WorkflowConfig is the complete validated configuration for a workflow.
type WorkflowConfig struct {
	ID                    WorkflowID
	Name                  string
	Statuses              []StatusConfig // ordered by position
	VisibilityPermissions []VisibilityPermission
	RoleStatusMap         map[RoleID][]StatusID
	CreatedAt             time.Time
	UpdatedAt             time.Time
}
