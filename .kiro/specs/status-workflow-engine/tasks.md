# Implementation Plan: Status Workflow Engine

## Overview

Build a configurable status workflow engine as a Go library, layered incrementally: core types → storage interfaces → validation → execution → public API. Each layer builds on the previous, with property-based tests validating correctness properties from the design document using gopter.

## Tasks

- [ ] 1. Define core types and error handling
  - [ ] 1.1 Create core type definitions and constants
    - Create `workflow` package with `types.go` containing: StatusID, RoleID, HookID, TemplateID, WorkflowID, ActorID, SystemActor constant, TransitionDirection enum, VisibilityLevel enum, HookEvent enum, HookExecutionMode enum
    - _Requirements: 1.1, 2.1, 3.1, 14.5_

  - [ ] 1.2 Create configuration types
    - Create `config.go` with: StatusConfig, TransitionRuleSet, DefaultTransitionRuleSet(), HookConfig, HookHandler, HookEventContext, VisibilityPermission, WorkflowConfig
    - Include struct tags and validation constraints (max 20 hooks per event, max 50 metadata pairs)
    - _Requirements: 6.1, 7.1, 14.1_

  - [ ] 1.3 Create template and instance types
    - Create `template.go` with: FlowTemplate, TemplateConnection, ComposedWorkflow
    - Create `instance.go` with: WorkflowInstance (with sync.RWMutex), StatusMetadataState, TransitionRecord
    - _Requirements: 13.1, 15.1, 4.6_

  - [ ] 1.4 Create error types and codes
    - Create `errors.go` with: ErrorCode enum (all 22 codes), WorkflowError struct with Error() method
    - _Requirements: 2.3, 4.4, 5.2, 11.2, 18.5_

  - [ ] 1.5 Create storage repository interfaces
    - Create `repository.go` with: WorkflowConfigRepository, WorkflowInstanceRepository, TransitionHistoryRepository interfaces
    - _Requirements: 18.1, 18.2, 18.3, 18.4, 18.6_

  - [ ] 1.6 Create validation types
    - Create `validation_types.go` with: DiagnosticReport, DiagnosticIssue, IssueType enum
    - _Requirements: 12.4_

- [ ] 2. Implement configuration validation layer
  - [ ] 2.1 Implement status ordering and uniqueness validation
    - Create `validator.go` with ConfigValidator struct
    - Validate unique status names, unique positions, no gaps in ordering
    - Validate "after this" and "before this" positioning with reference status existence checks
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.6, 1.7_

  - [ ]* 2.2 Write property tests for configuration uniqueness
    - **Property 1: Workflow Configuration Uniqueness Invariant**
    - **Validates: Requirements 1.6, 1.7**

  - [ ]* 2.3 Write property tests for relative positioning
    - **Property 2: Relative Positioning Correctness**
    - **Validates: Requirements 1.2, 1.3**

  - [ ]* 2.4 Write property test for invalid reference rejection
    - **Property 3: Invalid Reference Status Rejection**
    - **Validates: Requirements 1.4**

  - [ ] 2.5 Implement reachability validation
    - Create `reachability.go` with graph traversal from initial status
    - Detect unreachable statuses and dead-end (no outgoing) non-terminal statuses
    - _Requirements: 12.1, 12.2, 6.4_

  - [ ]* 2.6 Write property tests for reachability and dead-end detection
    - **Property 36: Reachability Validation**
    - **Property 37: Dead-End Detection**
    - **Validates: Requirements 12.1, 12.2, 6.4**

  - [ ] 2.7 Implement ambiguity and cycle detection
    - Detect self-targeting transitions and rejections
    - Detect inescapable cycles (no exit path from cycle)
    - Detect circular auto-move chains (up to depth 50)
    - Detect ambiguous rejection targets (multiple targets without deterministic rule)
    - Report all violations in a single diagnostic report
    - _Requirements: 5.5, 12.3, 12.5, 17.1, 17.2, 17.3, 17.5, 17.6_

  - [ ]* 2.8 Write property tests for self-targeting and cycle detection
    - **Property 14: No Self-Targeting**
    - **Property 38: Circular Auto-Move Detection**
    - **Property 53: Inescapable Cycle Rejection**
    - **Property 54: Multiple Violation Reporting**
    - **Validates: Requirements 5.5, 12.5, 17.1, 17.2, 17.3, 17.6**

  - [ ] 2.9 Implement transition rule validation
    - Validate that no status-role combination has all transitions disabled
    - Validate single default forward and backward transition per status
    - _Requirements: 6.3, 17.5_

  - [ ]* 2.10 Write property test for transition rules with defaults
    - **Property 16: Transition Rules with Defaults**
    - **Validates: Requirements 6.1, 6.5**

  - [ ] 2.11 Implement valid configuration acceptance
    - Return DiagnosticReport with Valid=true when all checks pass
    - _Requirements: 12.6_

  - [ ]* 2.12 Write property test for valid configuration acceptance
    - **Property 39: Valid Configuration Acceptance**
    - **Validates: Requirements 12.6**

- [ ] 3. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 4. Implement role and visibility management
  - [ ] 4.1 Implement role manager
    - Create `role_manager.go` with RoleManager struct
    - Validate role assignment per status (exactly one role per status)
    - Enforce role checks for transition actions
    - Support multi-role actors (union of permissions)
    - Handle missing role configuration error
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.6, 2.7_

  - [ ]* 4.2 Write property tests for role enforcement
    - **Property 4: Role Enforcement on Transitions**
    - **Property 6: Multi-Role Access Union**
    - **Validates: Requirements 2.2, 2.3, 2.6**

  - [ ] 4.3 Implement visibility manager
    - Create `visibility_manager.go` with VisibilityManager struct
    - Compute visible statuses as union of assigned + granted permissions
    - Enforce view_only (reject modifications) and edit (allow data mods, reject transitions) levels
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7_

  - [ ]* 4.4 Write property tests for visibility
    - **Property 7: Visibility Computation Correctness**
    - **Property 8: Visibility Level Enforcement**
    - **Validates: Requirements 3.1, 3.2, 3.3, 3.4, 3.5, 3.6**

- [ ] 5. Implement hook execution system
  - [ ] 5.1 Implement hook executor
    - Create `hook_executor.go` with HookExecutor struct
    - Execute hooks in registration order per event
    - Support synchronous and asynchronous execution modes
    - Implement halt_on_failure logic (halt vs log-and-continue)
    - Enforce 30-second default timeout
    - Enforce max 20 hooks per event limit
    - Support hook deregistration by ID
    - _Requirements: 14.1, 14.2, 14.3, 14.4, 14.5, 14.6, 14.7_

  - [ ]* 5.2 Write property tests for hook system
    - **Property 43: Hook Registration Limit**
    - **Property 44: Hook Execution Order**
    - **Property 45: Hook Halt-on-Failure Behavior**
    - **Property 46: Hook Event Context Completeness**
    - **Property 47: Hook Deregistration**
    - **Validates: Requirements 14.1, 14.2, 14.3, 14.4, 14.6, 14.7**

- [ ] 6. Implement transition execution layer
  - [ ] 6.1 Implement transition executor
    - Create `transition_executor.go` with TransitionExecutor struct
    - Execute forward transitions (move to next position)
    - Execute backward transitions (move to previous position)
    - Validate transition rules (can_reject, can_move_previous, can_move_next flags)
    - Check target status availability (not locked, not disabled)
    - Handle skipped target statuses (advance to next non-skipped)
    - Record transition events with timestamp, actor, source, target
    - Enforce boundary checks (no forward from last, no backward from first)
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6, 6.2, 7.5, 7.6_

  - [ ]* 6.2 Write property tests for transitions
    - **Property 9: Transition Direction Correctness**
    - **Property 10: Boundary Transition Rejection**
    - **Property 11: Transition Event Recording**
    - **Property 17: Disabled Transition Type Rejection**
    - **Property 20: Locked/Disabled Target Rejection**
    - **Property 21: Skip Auto-Advance**
    - **Validates: Requirements 4.1, 4.2, 4.5, 4.6, 6.2, 7.5, 7.6**

  - [ ] 6.3 Implement rejection logic
    - Handle reject_allowed flag (default true)
    - Route to custom rejection target or default previous status
    - Validate rejection target exists and is not self
    - Enforce rejection role authorization
    - Assign dynamic role inheritance to "rejected" status
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5, 5.6, 5.7, 5.8, 2.5_

  - [ ]* 6.4 Write property tests for rejection
    - **Property 5: Dynamic Role Inheritance on Rejection**
    - **Property 12: Reject-Allowed Flag Enforcement**
    - **Property 13: Custom Rejection Target Routing**
    - **Property 15: Rejection Role Authorization**
    - **Validates: Requirements 2.5, 5.1, 5.2, 5.3, 5.4, 5.7, 5.8**

- [ ] 7. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 8. Implement status operation controllers
  - [ ] 8.1 Implement auto-move controller
    - Create `auto_move.go` with AutoMoveController struct
    - Trigger auto-move forward when status with auto_move_forward=true is reached
    - Trigger auto-move backward on rejection to status with auto_move_backward=true
    - Use SystemActor, bypass role checks, record as "auto_actioned"
    - Execute hooks for auto-moved statuses (same order as manual)
    - Enforce max chain depth of 10 consecutive auto-transitions
    - Halt chain on hook failure with halt_on_failure=true
    - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.5, 9.6, 9.7, 9.8_

  - [ ]* 8.2 Write property tests for auto-move
    - **Property 27: Auto-Move Forward Execution**
    - **Property 28: Auto-Move Chain Depth Limit**
    - **Property 29: Auto-Move Hook Halt**
    - **Validates: Requirements 9.3, 9.5, 9.7, 9.8**

  - [ ] 8.3 Implement skip controller
    - Create `skip.go` with SkipController struct
    - Validate skippable flag (default false)
    - Advance to next non-skipped status
    - Record "skipped" in metadata with timestamp and actor
    - Execute skip-specific hooks before advancing
    - Halt on hook failure with halt_on_failure=true
    - Reject skip when no subsequent non-skipped status exists
    - _Requirements: 10.1, 10.2, 10.3, 10.4, 10.5, 10.6, 10.7_

  - [ ]* 8.4 Write property tests for skip
    - **Property 30: Non-Skippable Status Rejection**
    - **Property 31: Skip Metadata Recording**
    - **Property 32: No Valid Next Status Rejects Skip**
    - **Validates: Requirements 10.1, 10.3, 10.5, 10.7**

  - [ ] 8.5 Implement lock controller
    - Create `lock.go` with LockController struct
    - Lock status: set locked state, reject all transitions to/from, reject all modifications
    - Unlock status: restore normal operation
    - Execute lock/unlock hooks after state change
    - Handle idempotency errors (already locked, not locked)
    - _Requirements: 11.1, 11.2, 11.3, 11.4, 11.5, 11.6, 11.7, 11.8_

  - [ ]* 8.6 Write property tests for lock
    - **Property 33: Locked Status Rejects All Operations**
    - **Property 34: Lock/Unlock Round-Trip**
    - **Property 35: Lock/Unlock Idempotency Errors**
    - **Validates: Requirements 11.1, 11.2, 11.3, 11.6, 11.7, 11.8**

- [ ] 9. Implement metadata and status isolation
  - [ ] 9.1 Implement status metadata management
    - Create `metadata.go` with metadata initialization (all fields false)
    - Track state changes with UTC timestamps
    - Support metadata queries by status ID
    - Support filtering statuses by metadata field value
    - Handle invalid status ID and invalid filter field errors
    - _Requirements: 15.1, 15.2, 15.3, 15.4, 15.5, 15.6, 15.7_

  - [ ]* 9.2 Write property tests for metadata
    - **Property 48: Metadata Lifecycle Invariant**
    - **Property 49: Metadata Filter Correctness**
    - **Validates: Requirements 15.1, 15.2, 15.3, 15.4, 15.6**

  - [ ]* 9.3 Write property tests for status isolation
    - **Property 18: Status Isolation**
    - **Property 19: Hook Failure Containment**
    - **Validates: Requirements 7.1, 7.2, 7.3, 7.4**

- [ ] 10. Implement dynamic status management
  - [ ] 10.1 Implement status insertion and removal
    - Create `dynamic.go` with dynamic management logic
    - Insert status at position: create links from predecessor and to successor
    - Validate position range (1 to N)
    - Remove status: create direct links from predecessors to successors
    - Enforce minimum 2 statuses
    - Reject removal if active items exist at status
    - Verify integrity after modification (start/end exists, all reachable)
    - Rollback on integrity failure
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 8.7_

  - [ ]* 10.2 Write property tests for dynamic management
    - **Property 22: Dynamic Insertion Link Integrity**
    - **Property 23: Invalid Position Rejection**
    - **Property 24: Removal Link Preservation**
    - **Property 25: Minimum Status Count Enforcement**
    - **Property 26: Modification Integrity and Rollback**
    - **Validates: Requirements 8.1, 8.2, 8.3, 8.4, 8.5, 8.6**

- [ ] 11. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 12. Implement template system and flow composition
  - [ ] 12.1 Implement flow template management
    - Create `template_manager.go` with template CRUD operations
    - Validate template size (2-50 statuses)
    - Enforce unique template names
    - Support template instantiation (snapshot config at instantiation time)
    - _Requirements: 13.1, 13.2, 13.5, 13.6_

  - [ ] 12.2 Implement template composition
    - Compose 2-20 templates via connection points (terminal → initial)
    - Validate composed workflow (no unreachable statuses, all have outgoing transitions)
    - _Requirements: 13.3, 13.4_

  - [ ]* 12.3 Write property tests for templates
    - **Property 40: Template Size Boundaries**
    - **Property 41: Template Name Uniqueness**
    - **Property 42: Template Instantiation Immutability**
    - **Validates: Requirements 13.1, 13.2, 13.6**

  - [ ] 12.4 Implement flexible flow composition
    - Create workflows from any subset of 2+ statuses
    - Validate subset (no duplicates, all from available set, first=start, last=end)
    - Auto-configure transitions between consecutive statuses
    - Support multiple concurrent independent instances
    - _Requirements: 16.1, 16.2, 16.3, 16.4, 16.5, 16.6_

  - [ ]* 12.5 Write property tests for flow composition
    - **Property 50: Workflow Subset Validation**
    - **Property 51: Automatic Transition Configuration**
    - **Property 52: Instance Independence**
    - **Validates: Requirements 16.1, 16.2, 16.3, 16.4**

- [ ] 13. Implement Engine API and wire components together
  - [ ] 13.1 Implement Engine struct and initialization
    - Create `engine.go` with Engine struct holding all repositories and internal components
    - Implement NewEngine(opts EngineOptions) with repository nil-checks
    - Wire ConfigValidator, HookExecutor, RoleManager, VisibilityManager, TransitionExecutor, AutoMoveController, SkipController, LockController
    - _Requirements: 18.5_

  - [ ]* 13.2 Write property test for storage interface validation
    - **Property 55: Storage Interface Validation at Initialization**
    - **Validates: Requirements 18.5**

  - [ ] 13.3 Implement workflow lifecycle API methods
    - CreateWorkflow: validate config → persist → create instance at initial status
    - GetWorkflow: retrieve instance from repository
    - MoveNext, MovePrevious, Reject: acquire write lock → validate → execute → record
    - LockStatus, UnlockStatus, SkipStatus: delegate to controllers with write lock
    - InsertStatus, RemoveStatus: delegate to dynamic management with write lock
    - GetVisibleStatuses: acquire read lock → compute visibility
    - GetStatusMetadata, FilterByMetadata: acquire read lock → query metadata
    - _Requirements: 4.1, 4.2, 4.3, 11.1, 11.6, 10.2, 8.1, 8.3, 3.2, 15.4, 15.6_

  - [ ] 13.4 Implement template and hook API methods
    - CreateTemplate, ComposeTemplates, InstantiateTemplate: delegate to template manager
    - RegisterHook, DeregisterHook: delegate to hook executor with validation
    - ValidateConfig: delegate to ConfigValidator
    - _Requirements: 13.1, 13.3, 13.5, 14.1, 14.6, 12.4_

  - [ ]* 13.5 Write integration tests for end-to-end workflow lifecycle
    - Test create → transition → skip → lock → unlock → complete flow
    - Test concurrent access with multiple goroutines on same instance
    - Test auto-move chain execution
    - Use in-memory repository implementations for testing
    - _Requirements: 4.1, 9.3, 11.1, 16.4_

- [ ] 14. Implement test generators and in-memory repositories
  - [ ] 14.1 Create gopter generators for property tests
    - Create `workflow_test/generators.go` with: GenStatusID, GenRoleID, GenWorkflowConfig, GenTransitionRuleSet, GenHookConfig, GenVisibilityPermission, GenActorWithRoles
    - Ensure generators produce valid configurations for positive tests and targeted invalid configs for negative tests
    - _Requirements: All (testing infrastructure)_

  - [ ] 14.2 Create in-memory repository implementations for testing
    - Create `workflow_test/mock_repos.go` with in-memory implementations of all three repository interfaces
    - These serve as reference implementations and test infrastructure
    - _Requirements: 18.1, 18.2, 18.3, 18.4_

- [ ] 15. Final checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- Tasks marked with `*` are optional and can be skipped for faster MVP
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties from the design document (55 properties total)
- Unit tests validate specific examples and edge cases
- The gopter library is used for property-based testing as specified in the design
- All code is in Go with the `workflow` package name
- Per-instance sync.RWMutex is used for concurrency control
- Repository interfaces are consumer-implemented (no built-in storage)

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "1.4"] },
    { "id": 1, "tasks": ["1.2", "1.5", "1.6"] },
    { "id": 2, "tasks": ["1.3", "14.1", "14.2"] },
    { "id": 3, "tasks": ["2.1", "4.1", "4.3"] },
    { "id": 4, "tasks": ["2.2", "2.3", "2.4", "4.2", "4.4"] },
    { "id": 5, "tasks": ["2.5", "2.7", "2.9", "5.1"] },
    { "id": 6, "tasks": ["2.6", "2.8", "2.10", "2.11", "5.2"] },
    { "id": 7, "tasks": ["2.12", "6.1"] },
    { "id": 8, "tasks": ["6.2", "6.3"] },
    { "id": 9, "tasks": ["6.4", "8.1", "8.3", "8.5"] },
    { "id": 10, "tasks": ["8.2", "8.4", "8.6", "9.1"] },
    { "id": 11, "tasks": ["9.2", "9.3", "10.1"] },
    { "id": 12, "tasks": ["10.2", "12.1", "12.4"] },
    { "id": 13, "tasks": ["12.2", "12.3", "12.5"] },
    { "id": 14, "tasks": ["13.1"] },
    { "id": 15, "tasks": ["13.2", "13.3", "13.4"] },
    { "id": 16, "tasks": ["13.5"] }
  ]
}
```
