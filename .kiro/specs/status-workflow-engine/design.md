# Design Document: Status Workflow Engine

## Overview

The Status Workflow Engine is a Go library that provides a configurable, composable system for managing status-based workflows. It is designed to be embedded in domain applications (order systems, transaction systems, form submissions) where status-driven workflows are needed.

The engine operates as a pure library with no built-in storage — consumers implement repository interfaces to persist state using their preferred backend. The core design principles are:

1. **Isolation**: Each status operates independently with its own configuration, hooks, and metadata
2. **Composability**: Workflows are built from reusable templates and flexible status subsets
3. **Extensibility**: Hook system allows business logic integration at every workflow event
4. **Safety**: Comprehensive validation prevents ambiguous or invalid configurations at creation time
5. **Interface-driven storage**: Repository pattern enables any persistence backend

The engine manages workflow lifecycle through: configuration validation → instance creation → transition execution → event hooks → metadata tracking.

## Architecture

```mermaid
graph TB
    subgraph "Public API Layer"
        API[Engine API]
        Builder[Workflow Builder]
        TemplateAPI[Template API]
    end

    subgraph "Core Domain"
        WF[Workflow Instance]
        SM[Status Manager]
        TM[Transition Manager]
        RM[Role Manager]
        VM[Visibility Manager]
    end

    subgraph "Execution Layer"
        TE[Transition Executor]
        HE[Hook Executor]
        AM[Auto-Move Controller]
        SK[Skip Controller]
        LK[Lock Controller]
    end

    subgraph "Validation Layer"
        CV[Configuration Validator]
        RV[Reachability Validator]
        AV[Ambiguity Detector]
        SH[Self-Healing Diagnostics]
    end

    subgraph "Storage Interfaces"
        WFR[WorkflowConfigRepository]
        WIR[WorkflowInstanceRepository]
        THR[TransitionHistoryRepository]
    end

    API --> WF
    API --> SM
    API --> TM
    Builder --> CV
    TemplateAPI --> WFR

    WF --> SM
    WF --> TM
    TM --> RM
    TM --> VM
    TM --> TE

    TE --> HE
    TE --> AM
    TE --> SK
    TE --> LK

    CV --> RV
    CV --> AV
    CV --> SH

    SM --> WFR
    WF --> WIR
    TE --> THR
```

### Concurrency Model

The engine uses a **per-workflow-instance mutex** strategy for concurrency control:

- Each `WorkflowInstance` holds a `sync.RWMutex`
- Write operations (transitions, lock, skip, status modifications) acquire a write lock
- Read operations (metadata queries, visibility checks) acquire a read lock
- Configuration objects are immutable after validation — no locking needed for reads
- Auto-move chains hold the write lock for the entire chain duration to prevent interleaving
- Hook execution occurs within the lock scope to maintain atomicity (configurable timeout prevents deadlocks)

This approach provides safety without global contention — different workflow instances can operate concurrently without interference.

## Components and Interfaces

### Core Types

```go
package workflow

import (
    "context"
    "sync"
    "time"
)

// StatusID uniquely identifies a status within a workflow
type StatusID string

// RoleID identifies a role
type RoleID string

// HookID uniquely identifies a registered hook
type HookID string

// TemplateID uniquely identifies a flow template
type TemplateID string

// WorkflowID uniquely identifies a workflow instance
type WorkflowID string

// ActorID identifies the user or system performing an action
type ActorID string

// SystemActor is the built-in actor used for auto-move transitions
const SystemActor ActorID = "system"

// TransitionDirection represents the direction of a status transition
type TransitionDirection int

const (
    Forward TransitionDirection = iota
    Backward
)

// VisibilityLevel defines the access level for visibility permissions
type VisibilityLevel int

const (
    ViewOnly VisibilityLevel = iota
    Edit
)

// HookEvent defines the workflow events that can trigger hooks
type HookEvent int

const (
    OnTransition HookEvent = iota
    OnLock
    OnSkip
    OnUnlock
    OnAutoMove
    OnReject
)

// HookExecutionMode defines whether a hook runs synchronously or asynchronously
type HookExecutionMode int

const (
    Synchronous HookExecutionMode = iota
    Asynchronous
)
```

### Configuration Types

```go
// StatusConfig defines the configuration for a single status
type StatusConfig struct {
    ID              StatusID
    Position        int
    Role            RoleID
    Skippable       bool
    AutoMoveForward bool
    AutoMoveBackward bool
    TransitionRules map[RoleID]*TransitionRuleSet
    RejectionTarget *StatusID // nil means default to previous
    RejectAllowed   bool      // defaults to true
    RejectRoles     []RoleID  // empty means all roles allowed
    Hooks           map[HookEvent][]*HookConfig
    Metadata        map[string]string // max 50 key-value pairs
}

// TransitionRuleSet defines which transitions are allowed for a role at a status
type TransitionRuleSet struct {
    CanReject      bool // default: true
    CanMovePrevious bool // default: true
    CanMoveNext    bool // default: true
}

// DefaultTransitionRuleSet returns a rule set with all transitions enabled
func DefaultTransitionRuleSet() *TransitionRuleSet {
    return &TransitionRuleSet{
        CanReject:       true,
        CanMovePrevious: true,
        CanMoveNext:     true,
    }
}

// HookConfig defines the configuration for a single hook
type HookConfig struct {
    ID            HookID
    Event         HookEvent
    Handler       HookHandler
    HaltOnFailure bool // default: false
    Mode          HookExecutionMode
    Timeout       time.Duration // default: 30s
}

// HookHandler is the function signature for hook implementations
type HookHandler func(ctx context.Context, event *HookEventContext) error

// HookEventContext provides context to hook functions
type HookEventContext struct {
    SourceStatus StatusID
    TargetStatus StatusID
    Actor        ActorID
    Timestamp    time.Time
    Metadata     map[string]string
    Event        HookEvent
}

// VisibilityPermission grants a role access to a foreign status
type VisibilityPermission struct {
    Role    RoleID
    Status  StatusID
    Level   VisibilityLevel
}

// WorkflowConfig is the complete validated configuration for a workflow
type WorkflowConfig struct {
    Statuses             []StatusConfig // ordered by position
    VisibilityPermissions []VisibilityPermission
    RoleStatusMap        map[RoleID][]StatusID
}
```

### Template Types

```go
// FlowTemplate defines a reusable workflow template
type FlowTemplate struct {
    ID              TemplateID
    Name            string
    Statuses        []StatusConfig // 2-50 statuses
    InitialStatus   StatusID
    TerminalStatuses []StatusID
    CreatedAt       time.Time
}

// TemplateConnection defines how two templates connect
type TemplateConnection struct {
    FromTemplate  TemplateID
    FromTerminal  StatusID
    ToTemplate    TemplateID
    ToInitial     StatusID
}

// ComposedWorkflow represents multiple templates composed together
type ComposedWorkflow struct {
    Templates   []TemplateID // 2-20 templates
    Connections []TemplateConnection
}
```

### Workflow Instance

```go
// WorkflowInstance represents a running workflow
type WorkflowInstance struct {
    mu            sync.RWMutex
    ID            WorkflowID
    Config        *WorkflowConfig
    CurrentStatus StatusID
    StatusMetadata map[StatusID]*StatusMetadataState
    CreatedAt     time.Time
    UpdatedAt     time.Time
}

// StatusMetadataState tracks the operational state of a status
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

// TransitionRecord captures a single transition event
type TransitionRecord struct {
    WorkflowID   WorkflowID
    SourceStatus StatusID
    TargetStatus StatusID
    Actor        ActorID
    Direction    TransitionDirection
    Timestamp    time.Time
    EventType    string // "manual", "auto_actioned", "skip", "reject"
    Context      map[string]string
}
```

### Engine Interface

```go
// Engine is the primary interface for interacting with the workflow engine
type Engine struct {
    configRepo    WorkflowConfigRepository
    instanceRepo  WorkflowInstanceRepository
    historyRepo   TransitionHistoryRepository
    validator     *ConfigValidator
    hookExecutor  *HookExecutor
}

// NewEngine creates a new workflow engine with the provided repositories
func NewEngine(opts EngineOptions) (*Engine, error)

// EngineOptions contains the dependencies for engine initialization
type EngineOptions struct {
    ConfigRepo   WorkflowConfigRepository
    InstanceRepo WorkflowInstanceRepository
    HistoryRepo  TransitionHistoryRepository
}

// Workflow Operations
func (e *Engine) CreateWorkflow(ctx context.Context, config WorkflowConfig) (*WorkflowInstance, error)
func (e *Engine) GetWorkflow(ctx context.Context, id WorkflowID) (*WorkflowInstance, error)

// Transition Operations
func (e *Engine) MoveNext(ctx context.Context, workflowID WorkflowID, actor ActorID, roles []RoleID) error
func (e *Engine) MovePrevious(ctx context.Context, workflowID WorkflowID, actor ActorID, roles []RoleID) error
func (e *Engine) Reject(ctx context.Context, workflowID WorkflowID, actor ActorID, roles []RoleID) error

// Status Operations
func (e *Engine) LockStatus(ctx context.Context, workflowID WorkflowID, statusID StatusID) error
func (e *Engine) UnlockStatus(ctx context.Context, workflowID WorkflowID, statusID StatusID) error
func (e *Engine) SkipStatus(ctx context.Context, workflowID WorkflowID, statusID StatusID, actor ActorID) error

// Dynamic Management
func (e *Engine) InsertStatus(ctx context.Context, workflowID WorkflowID, config StatusConfig, position int) error
func (e *Engine) RemoveStatus(ctx context.Context, workflowID WorkflowID, statusID StatusID) error

// Visibility
func (e *Engine) GetVisibleStatuses(ctx context.Context, workflowID WorkflowID, roles []RoleID) ([]StatusID, error)

// Metadata
func (e *Engine) GetStatusMetadata(ctx context.Context, workflowID WorkflowID, statusID StatusID) (*StatusMetadataState, error)
func (e *Engine) FilterByMetadata(ctx context.Context, workflowID WorkflowID, field string, value bool) ([]StatusID, error)

// Template Operations
func (e *Engine) CreateTemplate(ctx context.Context, template FlowTemplate) error
func (e *Engine) ComposeTemplates(ctx context.Context, composed ComposedWorkflow) (*WorkflowConfig, error)
func (e *Engine) InstantiateTemplate(ctx context.Context, templateID TemplateID) (*WorkflowInstance, error)

// Hook Operations
func (e *Engine) RegisterHook(ctx context.Context, workflowID WorkflowID, statusID StatusID, config HookConfig) error
func (e *Engine) DeregisterHook(ctx context.Context, workflowID WorkflowID, statusID StatusID, hookID HookID) error

// Validation
func (e *Engine) ValidateConfig(ctx context.Context, config WorkflowConfig) (*DiagnosticReport, error)
```

### Storage Interfaces (Repository Pattern)

```go
// WorkflowConfigRepository persists and retrieves workflow configurations
type WorkflowConfigRepository interface {
    SaveConfig(ctx context.Context, id WorkflowID, config *WorkflowConfig) error
    GetConfig(ctx context.Context, id WorkflowID) (*WorkflowConfig, error)
    DeleteConfig(ctx context.Context, id WorkflowID) error
    
    // Template operations
    SaveTemplate(ctx context.Context, template *FlowTemplate) error
    GetTemplate(ctx context.Context, id TemplateID) (*FlowTemplate, error)
    GetTemplateByName(ctx context.Context, name string) (*FlowTemplate, error)
    ListTemplates(ctx context.Context) ([]*FlowTemplate, error)
    DeleteTemplate(ctx context.Context, id TemplateID) error
}

// WorkflowInstanceRepository persists and retrieves workflow instance state
type WorkflowInstanceRepository interface {
    SaveInstance(ctx context.Context, instance *WorkflowInstance) error
    GetInstance(ctx context.Context, id WorkflowID) (*WorkflowInstance, error)
    UpdateCurrentStatus(ctx context.Context, id WorkflowID, status StatusID) error
    UpdateMetadata(ctx context.Context, id WorkflowID, statusID StatusID, metadata *StatusMetadataState) error
    CountItemsAtStatus(ctx context.Context, id WorkflowID, statusID StatusID) (int, error)
    DeleteInstance(ctx context.Context, id WorkflowID) error
}

// TransitionHistoryRepository persists and retrieves transition history
type TransitionHistoryRepository interface {
    RecordTransition(ctx context.Context, record *TransitionRecord) error
    GetHistory(ctx context.Context, workflowID WorkflowID) ([]*TransitionRecord, error)
    GetHistoryForStatus(ctx context.Context, workflowID WorkflowID, statusID StatusID) ([]*TransitionRecord, error)
}
```

### Validation Types

```go
// DiagnosticReport contains validation results
type DiagnosticReport struct {
    Valid  bool
    Issues []DiagnosticIssue
}

// DiagnosticIssue represents a single validation problem
type DiagnosticIssue struct {
    Type        IssueType
    StatusID    StatusID
    Description string
    Resolution  string
}

// IssueType categorizes validation issues
type IssueType int

const (
    IssueUnreachableStatus IssueType = iota
    IssueNoOutgoingTransition
    IssueAmbiguousRejection
    IssueCircularAutoMove
    IssueSelfTransition
    IssueSelfRejection
    IssueDeadlockCycle
    IssueDuplicateStatus
    IssueDuplicatePosition
    IssueMissingRole
    IssueInvalidRejectionTarget
)
```

## Data Models

### Entity Relationship

```mermaid
erDiagram
    WorkflowConfig ||--o{ StatusConfig : contains
    WorkflowConfig ||--o{ VisibilityPermission : defines
    StatusConfig ||--o{ TransitionRuleSet : "has per role"
    StatusConfig ||--o{ HookConfig : "has per event"
    StatusConfig ||--|| RoleID : "assigned to"
    
    WorkflowInstance ||--|| WorkflowConfig : "based on"
    WorkflowInstance ||--o{ StatusMetadataState : tracks
    WorkflowInstance ||--o{ TransitionRecord : "history"
    
    FlowTemplate ||--o{ StatusConfig : defines
    ComposedWorkflow ||--o{ FlowTemplate : composes
    ComposedWorkflow ||--o{ TemplateConnection : connects
```

### State Machine for Status Lifecycle

```mermaid
stateDiagram-v2
    [*] --> Active: Created
    Active --> Locked: Lock
    Active --> Skipped: Skip (if skippable)
    Active --> Disabled: Disable
    Locked --> Active: Unlock
    Skipped --> Active: Unskip
    Disabled --> Active: Enable
    Active --> [*]: Removed
```

### Key Data Constraints

| Entity | Constraint | Value |
|--------|-----------|-------|
| StatusConfig.Hooks | Max hooks per event | 20 |
| StatusConfig.Metadata | Max key-value pairs | 50 |
| FlowTemplate.Statuses | Min/Max statuses | 2-50 |
| ComposedWorkflow.Templates | Min/Max templates | 2-20 |
| Auto-move chain | Max consecutive transitions | 10 |
| Circular auto-move detection | Max traversal depth | 50 |
| HookConfig.Timeout | Default timeout | 30 seconds |
| Status insertion | Minimum position index | 1 |
| Workflow minimum | Minimum statuses | 2 |

### Transition Execution Flow

```mermaid
sequenceDiagram
    participant Client
    participant Engine
    participant RoleManager
    participant TransitionExecutor
    participant HookExecutor
    participant AutoMoveController
    participant Repository

    Client->>Engine: MoveNext(workflowID, actor, roles)
    Engine->>Repository: GetInstance(workflowID)
    Engine->>RoleManager: ValidateRole(actor, roles, currentStatus)
    alt Role Invalid
        Engine-->>Client: Error: insufficient permissions
    end
    Engine->>TransitionExecutor: Execute(instance, Forward)
    TransitionExecutor->>TransitionExecutor: Check transition rules
    TransitionExecutor->>TransitionExecutor: Check target status (locked/disabled?)
    alt Target is skipped
        TransitionExecutor->>TransitionExecutor: Find next non-skipped status
    end
    TransitionExecutor->>HookExecutor: ExecuteHooks(OnTransition, context)
    alt Hook fails with halt_on_failure=true
        TransitionExecutor-->>Client: Error: hook failed
    end
    TransitionExecutor->>Repository: UpdateCurrentStatus
    TransitionExecutor->>Repository: RecordTransition
    
    alt Target has auto_move_forward
        TransitionExecutor->>AutoMoveController: TriggerAutoMove(instance, depth=1)
        AutoMoveController->>AutoMoveController: Check depth <= 10
        AutoMoveController->>HookExecutor: ExecuteHooks(OnAutoMove, context)
        AutoMoveController->>Repository: UpdateCurrentStatus
        AutoMoveController->>Repository: RecordTransition (auto_actioned)
    end
    
    Engine-->>Client: Success
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system — essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Workflow Configuration Uniqueness Invariant

*For any* valid workflow configuration, every status SHALL have a unique name and a unique integer position, such that no two statuses share the same name or the same position value.

**Validates: Requirements 1.6, 1.7**

### Property 2: Relative Positioning Correctness

*For any* workflow and any valid reference status, inserting a new status "after" the reference SHALL place it at position reference+1, and inserting "before" SHALL place it at position reference, with all subsequent statuses shifted accordingly.

**Validates: Requirements 1.2, 1.3**

### Property 3: Invalid Reference Status Rejection

*For any* workflow configuration that references a non-existent status in a positioning directive, the engine SHALL reject the configuration and return an error identifying the invalid reference.

**Validates: Requirements 1.4**

### Property 4: Role Enforcement on Transitions

*For any* workflow instance, status, and actor, a transition action SHALL succeed if and only if the actor holds the role assigned to the current status. Actors without the assigned role SHALL be rejected with an error.

**Validates: Requirements 2.2, 2.3**

### Property 5: Dynamic Role Inheritance on Rejection

*For any* rejection action from status S, the "rejected" status SHALL dynamically inherit the role of status S (the rejecting status) at the time of rejection.

**Validates: Requirements 2.5**

### Property 6: Multi-Role Access Union

*For any* actor holding multiple roles, the actor SHALL be permitted to perform actions on any status mapped to any of their assigned roles.

**Validates: Requirements 2.6**

### Property 7: Visibility Computation Correctness

*For any* set of roles held by a user, the visible statuses SHALL equal the union of (a) statuses assigned to those roles and (b) statuses for which any of those roles has been granted a visibility permission.

**Validates: Requirements 3.1, 3.2, 3.3, 3.4**

### Property 8: Visibility Level Enforcement

*For any* status with a "view_only" visibility permission, modification attempts SHALL be rejected. *For any* status with an "edit" visibility permission, data modifications SHALL succeed but state-transition attempts SHALL be rejected.

**Validates: Requirements 3.5, 3.6**

### Property 9: Transition Direction Correctness

*For any* valid forward transition from status at position P, the resulting status SHALL be at position P+1. *For any* valid backward transition from position P, the resulting status SHALL be at position P-1.

**Validates: Requirements 4.1, 4.2**

### Property 10: Boundary Transition Rejection

*For any* workflow instance at the first status, a backward transition SHALL be rejected. *For any* instance at the last status, a forward transition SHALL be rejected. In both cases, the current status SHALL remain unchanged.

**Validates: Requirements 4.5**

### Property 11: Transition Event Recording

*For any* executed transition, the engine SHALL record a transition event containing a non-zero timestamp, the actor identifier, the source status, and the target status.

**Validates: Requirements 4.6**

### Property 12: Reject-Allowed Flag Enforcement

*For any* status with reject_allowed set to false, all rejection requests from that status SHALL be denied. When not explicitly configured, reject_allowed SHALL default to true.

**Validates: Requirements 5.1, 5.2**

### Property 13: Custom Rejection Target Routing

*For any* status with a configured rejection target T, a rejection from that status SHALL route to T instead of the immediate predecessor.

**Validates: Requirements 5.3, 5.4**

### Property 14: No Self-Targeting

*For any* workflow configuration, the engine SHALL reject configurations where a status defines a forward transition targeting itself OR a rejection target equal to itself.

**Validates: Requirements 5.5, 17.1, 17.2**

### Property 15: Rejection Role Authorization

*For any* status with a configured list of permitted rejection roles, only actors holding a role in that list SHALL be able to reject from that status. When not configured, all roles SHALL be permitted.

**Validates: Requirements 5.7, 5.8**

### Property 16: Transition Rules with Defaults

*For any* status-role combination, the three transition flags (can_reject, can_move_previous, can_move_next) SHALL be independently settable and retrievable. When no explicit configuration exists, all three SHALL default to true.

**Validates: Requirements 6.1, 6.5**

### Property 17: Disabled Transition Type Rejection

*For any* status-role combination where a transition flag is set to false, attempting that transition type SHALL be rejected with an error identifying the disabled type, status, and role.

**Validates: Requirements 6.2**

### Property 18: Status Isolation

*For any* workflow, modifying the configuration, state (enable/disable/lock/skip), or hooks of one status SHALL leave all other statuses' configuration, state, and hooks unchanged.

**Validates: Requirements 7.1, 7.2, 7.3**

### Property 19: Hook Failure Containment

*For any* hook execution failure on a status, the failure SHALL be confined to that status and SHALL NOT alter the state or configuration of any other status in the workflow.

**Validates: Requirements 7.4**

### Property 20: Locked/Disabled Target Rejection

*For any* transition targeting a status that is currently locked or disabled, the transition SHALL be rejected without modifying the source status or any other status.

**Validates: Requirements 7.5**

### Property 21: Skip Auto-Advance

*For any* transition targeting a skipped status, the workflow SHALL automatically advance to the next non-skipped status in the sequence, executing skip hooks for each skipped status traversed.

**Validates: Requirements 7.6, 10.2**

### Property 22: Dynamic Insertion Link Integrity

*For any* status inserted at position P (where 1 ≤ P ≤ N), the engine SHALL create a transition link from the status at P-1 to the new status, and from the new status to the status previously at P.

**Validates: Requirements 8.1**

### Property 23: Invalid Position Rejection

*For any* insertion with position < 1 or > N (current status count), the engine SHALL reject the insertion with an error indicating the valid range.

**Validates: Requirements 8.2**

### Property 24: Removal Link Preservation

*For any* status removed from a workflow, the engine SHALL create direct transition links from each predecessor to each successor of the removed status.

**Validates: Requirements 8.3**

### Property 25: Minimum Status Count Enforcement

*For any* workflow with exactly 2 statuses, removal of any status SHALL be rejected with an error indicating the minimum count requirement.

**Validates: Requirements 8.4**

### Property 26: Modification Integrity and Rollback

*For any* dynamic modification (insertion or removal) that would produce a workflow failing integrity verification (missing start/end, unreachable statuses), the engine SHALL reject the modification and restore the workflow to its pre-modification state.

**Validates: Requirements 8.5, 8.6**

### Property 27: Auto-Move Forward Execution

*For any* status configured with auto_move_forward=true, when the workflow arrives at that status, the engine SHALL automatically transition to the next status using the "system" actor, bypassing role checks, and recording the transition as "auto_actioned".

**Validates: Requirements 9.3, 9.5**

### Property 28: Auto-Move Chain Depth Limit

*For any* cascading auto-move chain, if the chain exceeds 10 consecutive automatic transitions, the engine SHALL halt the chain and leave the item at the current status with an error recorded.

**Validates: Requirements 9.7**

### Property 29: Auto-Move Hook Halt

*For any* auto-move chain, if a hook with halt_on_failure=true fails during execution, the engine SHALL halt the chain at the status where the hook failed.

**Validates: Requirements 9.8**

### Property 30: Non-Skippable Status Rejection

*For any* status with skippable=false, a skip request SHALL be rejected. The skippable flag SHALL default to false when not explicitly configured.

**Validates: Requirements 10.1, 10.5**

### Property 31: Skip Metadata Recording

*For any* successful skip operation, the engine SHALL record "skipped" in the status metadata with a UTC timestamp and the actor who performed the skip.

**Validates: Requirements 10.3**

### Property 32: No Valid Next Status Rejects Skip

*For any* skip request where no subsequent non-skipped status exists in the sequence, the engine SHALL reject the skip with an error.

**Validates: Requirements 10.7**

### Property 33: Locked Status Rejects All Operations

*For any* locked status, the engine SHALL reject all transition requests (to or from), all modification requests (rename, delete, metadata changes), and return an error specifying the locked state.

**Validates: Requirements 11.2, 11.3**

### Property 34: Lock/Unlock Round-Trip

*For any* status, locking then unlocking SHALL restore normal operation (transitions and modifications re-enabled).

**Validates: Requirements 11.1, 11.6**

### Property 35: Lock/Unlock Idempotency Errors

*For any* already-locked status, a lock request SHALL return an error. *For any* non-locked status, an unlock request SHALL return an error.

**Validates: Requirements 11.7, 11.8**

### Property 36: Reachability Validation

*For any* workflow configuration, the validator SHALL detect and report every non-initial status that has no incoming transition path from the initial status.

**Validates: Requirements 12.1, 6.4**

### Property 37: Dead-End Detection

*For any* workflow configuration, the validator SHALL detect and report every non-terminal status that has no outgoing transitions.

**Validates: Requirements 12.2**

### Property 38: Circular Auto-Move Detection

*For any* workflow configuration with auto-move chains, the validator SHALL detect chains that revisit a previously visited status (up to depth 50) and report them.

**Validates: Requirements 12.5**

### Property 39: Valid Configuration Acceptance

*For any* workflow configuration that passes all validation rules (reachability, no dead-ends, no ambiguity, no circular auto-moves), the validator SHALL return a response indicating the configuration is valid.

**Validates: Requirements 12.6**

### Property 40: Template Size Boundaries

*For any* flow template, the engine SHALL accept templates with 2-50 statuses and reject templates outside this range.

**Validates: Requirements 13.1**

### Property 41: Template Name Uniqueness

*For any* template creation where the name matches an existing template, the engine SHALL reject the creation.

**Validates: Requirements 13.2**

### Property 42: Template Instantiation Immutability

*For any* instantiated workflow, subsequent modifications to the source template SHALL NOT affect the running instance.

**Validates: Requirements 13.6**

### Property 43: Hook Registration Limit

*For any* event on a status, the engine SHALL accept up to 20 hook registrations and reject the 21st with an error indicating the limit.

**Validates: Requirements 14.1, 14.7**

### Property 44: Hook Execution Order

*For any* event with multiple registered hooks, the engine SHALL execute them in registration order.

**Validates: Requirements 14.2**

### Property 45: Hook Halt-on-Failure Behavior

*For any* hook with halt_on_failure=true that returns an error, the engine SHALL halt the operation. *For any* hook with halt_on_failure=false that fails, the engine SHALL log the failure and continue executing remaining hooks.

**Validates: Requirements 14.3**

### Property 46: Hook Event Context Completeness

*For any* hook invocation, the event context SHALL contain source status, target status, actor identifier, timestamp, and metadata map.

**Validates: Requirements 14.4**

### Property 47: Hook Deregistration

*For any* deregistered hook, subsequent event triggers SHALL NOT execute that hook.

**Validates: Requirements 14.6**

### Property 48: Metadata Lifecycle Invariant

*For any* newly created status, all metadata boolean fields SHALL be initialized to false. *For any* state change (field transitions between true/false), the engine SHALL record a UTC timestamp of the change. *For any* metadata query, the engine SHALL return all fields with current values and timestamps.

**Validates: Requirements 15.1, 15.2, 15.3, 15.4**

### Property 49: Metadata Filter Correctness

*For any* filter query on a valid metadata field, the engine SHALL return exactly the set of statuses where that field matches the specified value.

**Validates: Requirements 15.6**

### Property 50: Workflow Subset Validation

*For any* workflow creation request, the engine SHALL accept subsets of 2+ statuses with no duplicates and all statuses from the available set, designating first as start and last as end. Invalid subsets SHALL be rejected with specific error indication.

**Validates: Requirements 16.1, 16.2, 16.5, 16.6**

### Property 51: Automatic Transition Configuration

*For any* workflow created from a valid status subset, the engine SHALL automatically configure transitions between each consecutive pair of statuses in the provided order.

**Validates: Requirements 16.3**

### Property 52: Instance Independence

*For any* two concurrent workflow instances, modifications to one instance SHALL NOT affect the other instance's state or configuration.

**Validates: Requirements 16.4**

### Property 53: Inescapable Cycle Rejection

*For any* workflow configuration containing a transition cycle where no status in the cycle has a transition leading outside the cycle, the engine SHALL reject the configuration.

**Validates: Requirements 17.3**

### Property 54: Multiple Violation Reporting

*For any* workflow configuration with multiple constraint violations, the engine SHALL report ALL detected violations in a single error response.

**Validates: Requirements 17.6**

### Property 55: Storage Interface Validation at Initialization

*For any* engine initialization where any required repository interface is nil or not provided, the engine SHALL return an error indicating which interface is missing.

**Validates: Requirements 18.5**

## Error Handling

### Error Types

The engine defines a structured error hierarchy:

```go
package workflow

import "fmt"

// ErrorCode categorizes workflow errors
type ErrorCode int

const (
    ErrInvalidConfig ErrorCode = iota
    ErrInsufficientRole
    ErrTransitionDenied
    ErrStatusLocked
    ErrStatusDisabled
    ErrStatusNotFound
    ErrStatusNotSkippable
    ErrNoValidTarget
    ErrMaxAutoMoveDepth
    ErrHookFailed
    ErrHookLimitReached
    ErrMinimumStatuses
    ErrActiveItems
    ErrDuplicateName
    ErrInvalidPosition
    ErrSelfTarget
    ErrAlreadyLocked
    ErrNotLocked
    ErrMissingRepository
    ErrTemplateSizeInvalid
    ErrDuplicateTemplateName
    ErrInvalidMetadataField
    ErrVisibilityDenied
)

// WorkflowError is the standard error type returned by the engine
type WorkflowError struct {
    Code       ErrorCode
    Message    string
    StatusID   StatusID
    Role       RoleID
    Details    map[string]string
}

func (e *WorkflowError) Error() string {
    return fmt.Sprintf("[%d] %s (status: %s)", e.Code, e.Message, e.StatusID)
}
```

### Error Handling Strategy

1. **Validation errors** are returned immediately during configuration — the engine never stores invalid configurations
2. **Runtime errors** (role checks, lock checks, boundary checks) are returned before any state mutation occurs
3. **Hook errors** follow the halt_on_failure flag — halting hooks cause operation rollback, non-halting hooks are logged and execution continues
4. **Auto-move chain errors** halt the chain at the current position and record the error in metadata
5. **Repository errors** are wrapped and propagated to the caller — the engine does not retry storage operations
6. **Concurrent access** is handled by the per-instance mutex — no deadlock errors are possible within a single instance

### Rollback Semantics

- Configuration validation: no state is ever written for invalid configs
- Dynamic modifications (insert/remove): if integrity check fails, the in-memory state is restored to pre-modification snapshot
- Hook failures with halt_on_failure=true: the transition is not committed, current status remains unchanged
- Auto-move chain halt: the item stays at the last successfully reached status

## Testing Strategy

### Property-Based Testing

The engine's core logic is highly suitable for property-based testing due to:
- Pure function behavior (given config + state → deterministic output)
- Large input space (arbitrary status sequences, role combinations, transition paths)
- Universal invariants (isolation, correctness of routing, validation completeness)

**Library**: [gopter](https://github.com/leanovate/gopter) — a Go property-based testing library inspired by ScalaCheck

**Configuration**:
- Minimum 100 iterations per property test
- Each property test tagged with: `// Feature: status-workflow-engine, Property {N}: {title}`

**Generators needed**:
- `GenStatusID()` — random valid status identifiers
- `GenRoleID()` — random valid role identifiers
- `GenWorkflowConfig(minStatuses, maxStatuses)` — random valid workflow configurations
- `GenTransitionRuleSet()` — random transition rule combinations
- `GenHookConfig()` — random hook configurations
- `GenVisibilityPermission()` — random visibility permissions
- `GenActorWithRoles(roles)` — random actors with specified role sets

### Unit Tests

Unit tests cover:
- Specific example scenarios (the role mappings in Req 2.4)
- Edge cases (exactly 2 statuses, exactly 50 template statuses, exactly 20 hooks)
- Error message content verification
- Timeout behavior for hooks
- Async hook execution mode

### Integration Tests

Integration tests verify:
- Repository interface contract compliance (using an in-memory test implementation)
- End-to-end workflow lifecycle (create → transition → complete)
- Concurrent access patterns (multiple goroutines operating on same instance)
- Auto-move chain execution timing

