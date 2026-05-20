# Requirements Document

## Introduction

A configurable status workflow engine in Go that provides a flexible, composable system for managing status-based workflows. The engine supports configurable status ordering, role-based access control, dynamic transitions, auto-move capabilities, and reusable flow templates. It is designed to be embedded in various domain applications (order systems, transaction systems, form submissions) where status-driven workflows are needed.

## Glossary

- **Workflow_Engine**: The core system that manages status transitions, role permissions, and workflow execution
- **Status**: A discrete state within a workflow (e.g., due, prepare, review, approve, approved, submit, submitted, rejected)
- **Transition**: A movement from one status to another, either forward (advance) or backward (reject/revert)
- **Role**: A named permission group assigned to a status, determining who can operate on that status (e.g., data_provider, preparer, reviewer, approver, submitter)
- **Flow_Template**: A reusable, composable workflow definition that specifies a sequence of statuses and their configuration
- **Auto_Move**: A configuration on a status that causes automatic advancement or rejection to the next or previous status without manual intervention
- **Hook**: A user-defined action that executes when a specific workflow event occurs (state change, lock, skip, etc.)
- **Lock**: A state applied to a status that prevents any further transitions or actions on that status
- **Skip**: A configuration that allows a status to be bypassed in the workflow sequence
- **Rejection_Target**: The configured destination status when a rejection occurs from a given status
- **Visibility_Permission**: A special grant allowing a role to view or interact with statuses outside their default assignment
- **Status_Metadata**: Data describing the current operational state of a status (skipped, auto-actioned, disabled, locked)
- **Workflow_Configuration**: The complete definition of a workflow including status order, roles, transitions, and rules

## Requirements

### Requirement 1: Configurable Status Order

**User Story:** As a workflow designer, I want to define the execution order of statuses in a workflow, so that I can create flexible sequences tailored to different business processes.

#### Acceptance Criteria

1. THE Workflow_Engine SHALL allow definition of a status sequence with explicit ordering using integer position values starting from 0
2. WHEN a workflow is configured, THE Workflow_Engine SHALL support "after this" positioning to place a status immediately after a specified reference status in the sequence
3. WHEN a workflow is configured, THE Workflow_Engine SHALL support "before this" positioning to place a status immediately before a specified reference status in the sequence
4. IF a positioning request references a status that does not exist in the workflow, THEN THE Workflow_Engine SHALL reject the configuration and return an error identifying the invalid reference status
5. THE Workflow_Engine SHALL reject configurations where status ordering creates circular dependencies
6. THE Workflow_Engine SHALL validate that every status in a workflow has a defined position in the sequence and that no two statuses share the same position
7. THE Workflow_Engine SHALL reject configurations that contain duplicate status names within the same workflow

### Requirement 2: Role-Based Access Control

**User Story:** As a system administrator, I want each status to have a dedicated role with fixed permissions, so that only authorized users can operate on their assigned statuses.

#### Acceptance Criteria

1. THE Workflow_Engine SHALL assign exactly one role to each status in a workflow
2. THE Workflow_Engine SHALL enforce that only users with the assigned role for a given status can perform state-transition actions on that status
3. IF a user without the assigned role attempts an action on a status, THEN THE Workflow_Engine SHALL reject the action and return an error indicating that the user lacks the required role for that status
4. THE Workflow_Engine SHALL enforce the following role-to-status mappings: due→data_provider, prepare→preparer, review→reviewer, approve→approver, approved→approver, submit→submitter, submitted→submitter
5. THE Workflow_Engine SHALL assign the "rejected" status the role of the status that performed the rejection action, inheriting the rejecting status's role dynamically at the time of rejection
6. IF a user holds multiple roles, THEN THE Workflow_Engine SHALL permit the user to perform actions on any status mapped to any of their assigned roles
7. IF a status is encountered that has no role mapping configured, THEN THE Workflow_Engine SHALL reject all actions on that status and return an error indicating a missing role configuration

### Requirement 3: Role-Based Visibility Control

**User Story:** As a workflow designer, I want each role to see only their assigned statuses by default, so that users are not overwhelmed with irrelevant workflow states.

#### Acceptance Criteria

1. THE Workflow_Engine SHALL restrict status visibility to the role assigned to that status by default
2. WHEN a user queries visible statuses, THE Workflow_Engine SHALL return only statuses assigned to the user's role combined with any statuses for which the role has been granted a visibility permission
3. WHEN a user holds multiple roles, THE Workflow_Engine SHALL return the union of visible statuses across all assigned roles
4. WHEN a visibility permission is granted to a role for a foreign status, THE Workflow_Engine SHALL include that status in the role's visible statuses
5. WHEN a visibility permission specifies "view_only" access, THE Workflow_Engine SHALL allow reading the foreign status but reject any attempt to modify data or transition items at that status, returning an error indication that the role lacks edit access
6. WHEN a visibility permission specifies "edit" access, THE Workflow_Engine SHALL allow both reading and modifying data on the foreign status, but SHALL NOT grant state-transition rights which remain restricted to the assigned role per Requirement 2
7. IF a user attempts to modify a status for which their role has no visibility permission, THEN THE Workflow_Engine SHALL reject the operation and return an error indication that the status is not accessible to the user's role

### Requirement 4: Status Transitions

**User Story:** As a workflow user, I want to move statuses forward or backward according to configured rules, so that I can advance or correct the workflow state.

#### Acceptance Criteria

1. WHEN a user with the assigned role for the current status requests a forward transition, THE Workflow_Engine SHALL move the status to the next configured status in the sequence
2. WHEN a user with the assigned role for the current status requests a backward transition, THE Workflow_Engine SHALL move the status to the previous configured status in the sequence
3. WHEN a transition request is received, THE Workflow_Engine SHALL validate that the requesting user holds the assigned role for the current status and that the requested direction is permitted by the status configuration before executing the transition
4. IF the requesting user does not hold the assigned role for the current status, THEN THE Workflow_Engine SHALL reject the transition request, preserve the current status unchanged, and return an error indicating insufficient role permissions
5. IF the current status has no next status in the sequence and a forward transition is requested, or has no previous status and a backward transition is requested, THEN THE Workflow_Engine SHALL reject the transition request, preserve the current status unchanged, and return an error indicating no valid target status exists
6. WHEN a transition is executed, THE Workflow_Engine SHALL record the transition event with timestamp, actor, source status, and target status

### Requirement 5: Configurable Rejection

**User Story:** As a workflow designer, I want to configure whether rejection is allowed per status and per role, so that I can control which statuses support backward movement.

#### Acceptance Criteria

1. THE Workflow_Engine SHALL evaluate a "reject_allowed" flag per status, defaulting to true when not explicitly configured
2. IF rejection is disabled for a status and a rejection request is received from that status, THEN THE Workflow_Engine SHALL deny the request and return an error indicating rejection is not permitted from that status
3. THE Workflow_Engine SHALL support a single configurable rejection target per status, overriding the default previous-status behavior
4. IF a custom rejection target is configured for a status, THEN THE Workflow_Engine SHALL route rejections to the specified target status instead of the immediate predecessor
5. THE Workflow_Engine SHALL reject any configuration where a status is configured to reject to itself
6. THE Workflow_Engine SHALL reject any configuration where a rejection target references a status that does not exist in the workflow definition
7. THE Workflow_Engine SHALL support a configurable list of roles permitted to perform rejection per status, defaulting to all roles when not explicitly configured
8. IF a user without a permitted rejection role attempts to reject from a status, THEN THE Workflow_Engine SHALL deny the request and return an error indicating the user's role is not authorized to reject from that status

### Requirement 6: Configurable Transition Rules

**User Story:** As a workflow designer, I want to configure which transition types (reject, move-to-previous, move-to-next) are available per status and role, so that I can precisely control workflow movement options.

#### Acceptance Criteria

1. THE Workflow_Engine SHALL allow setting and retrieving independent boolean flags "can_reject", "can_move_previous", and "can_move_next" per combination of status and role
2. IF a transition request is made for a transition type whose flag is set to false for the requesting role's current status, THEN THE Workflow_Engine SHALL reject the request and return an error message indicating the disabled transition type, the current status, and the role
3. WHEN a workflow is created or its transition rules are updated, THE Workflow_Engine SHALL validate the transition rule configuration and reject configurations that produce a status with no outbound transitions enabled for any assigned role
4. IF a transition rule configuration creates an unreachable status (a status with no inbound transition path from the initial status), THEN THE Workflow_Engine SHALL report a validation warning identifying the unreachable status
5. IF no transition rule configuration is explicitly set for a given status-role combination, THEN THE Workflow_Engine SHALL default all three flags ("can_reject", "can_move_previous", "can_move_next") to true

### Requirement 7: Independent Status Operation

**User Story:** As a workflow designer, I want each status to operate independently with its own configuration, so that changes to one status do not affect others.

#### Acceptance Criteria

1. THE Workflow_Engine SHALL maintain each status as an isolated unit with its own role, transition rules, hooks (maximum 20 per status), and metadata (maximum 50 key-value pairs per status), such that no status shares mutable configuration state with another status
2. WHEN a status configuration is modified, THE Workflow_Engine SHALL preserve the configuration of all other statuses in the workflow unchanged, including their roles, transition rules, hooks, and metadata
3. WHEN a status is enabled, disabled, locked, or skipped, THE Workflow_Engine SHALL preserve the current state and configuration of all other statuses in the workflow unchanged
4. IF a hook execution fails on a given status, THEN THE Workflow_Engine SHALL confine the failure to that status and shall not alter the state or configuration of any other status in the workflow
5. IF a transition targets a status that is currently disabled or locked, THEN THE Workflow_Engine SHALL reject the transition and return an error indicating the target status is unavailable, without modifying the source status or any other status
6. IF a transition targets a status that is currently marked as skipped, THEN THE Workflow_Engine SHALL automatically advance the workflow to the next non-skipped status in the sequence, executing skip hooks for the skipped status

### Requirement 8: Dynamic Status Management

**User Story:** As a workflow administrator, I want to add or remove statuses from an existing workflow at runtime, so that I can adapt workflows to changing business needs.

#### Acceptance Criteria

1. WHEN a new status is inserted into a workflow at a specified position index (1 to N, where N is the current number of statuses), THE Workflow_Engine SHALL place the status at that index, create a transition link from the status at index-1 to the new status, and create a transition link from the new status to the status previously at that index
2. IF a new status insertion specifies a position index less than 1 or greater than the current number of statuses, THEN THE Workflow_Engine SHALL reject the insertion and return an error message indicating the valid position range (1 to N)
3. WHEN a status is removed from a workflow, THE Workflow_Engine SHALL create a direct transition link from each predecessor status of the removed status to each successor status of the removed status
4. IF removal of a status would result in a workflow with fewer than 2 statuses, THEN THE Workflow_Engine SHALL reject the removal and return an error message indicating the minimum status count requirement
5. WHEN a dynamic modification (insertion or removal) is applied, THE Workflow_Engine SHALL verify that the resulting workflow contains at least one start status, at least one end status, and that every status is reachable from the start status through transition links
6. IF a dynamic modification produces a workflow that fails the integrity verification in criterion 5, THEN THE Workflow_Engine SHALL reject the modification, restore the workflow to its state immediately before the modification, and return an error message indicating which integrity rule was violated
7. IF a status being removed has active workflow items currently in that status, THEN THE Workflow_Engine SHALL reject the removal and return an error message indicating the count of active items blocking the operation

### Requirement 9: Auto-Move Status

**User Story:** As a workflow designer, I want to configure statuses to automatically advance or reject without manual intervention, so that intermediate statuses can be automated.

#### Acceptance Criteria

1. THE Workflow_Engine SHALL support an "auto_move_forward" boolean configuration flag per status that, when set to true, enables automatic forward transition from that status
2. THE Workflow_Engine SHALL support an "auto_move_backward" boolean configuration flag per status that, when set to true, enables automatic rejection propagation from that status
3. WHEN a status configured with auto_move_forward is reached, THE Workflow_Engine SHALL automatically initiate a transition to the next status in the configured sequence within 5 seconds of arrival at that status
4. WHEN a status configured with auto_move_backward receives a rejection, THE Workflow_Engine SHALL automatically propagate the rejection to the previous status in the configured sequence within 5 seconds of receiving the rejection
5. WHEN an auto-move transition is executed, THE Workflow_Engine SHALL use a built-in "system" actor, bypass role checks, and record the transition as "auto_actioned" in the status metadata with the original triggering actor noted in the event context
6. THE Workflow_Engine SHALL execute all configured hooks for auto-moved statuses in the same order and with the same parameters as if the transition were manual
7. IF a cascading auto-move chain exceeds 10 consecutive automatic transitions, THEN THE Workflow_Engine SHALL halt the chain, leave the item at the current status, and record an error indicating a maximum auto-move depth was reached
8. IF a hook with "halt_on_failure" set to true fails during an auto-move transition, THEN THE Workflow_Engine SHALL halt the auto-move chain, leave the item at the status where the hook failed, and record an error indicating which hook failed

### Requirement 10: Skip Status

**User Story:** As a workflow designer, I want to configure statuses that can be skipped in the workflow sequence, so that optional steps can be bypassed when not needed.

#### Acceptance Criteria

1. THE Workflow_Engine SHALL allow each status in a workflow definition to be configured with a "skippable" boolean flag that defaults to false
2. WHEN a skippable status is skipped, THE Workflow_Engine SHALL advance the workflow to the next non-skipped status in the sequence
3. WHEN a status is skipped, THE Workflow_Engine SHALL record "skipped" in the status metadata with timestamp and actor
4. WHEN a status is skipped, THE Workflow_Engine SHALL execute skip-specific hooks registered for that status before advancing to the next status
5. IF a skip is requested on a status whose "skippable" flag is false, THEN THE Workflow_Engine SHALL reject the skip request and return an error indicating the status is not skippable
6. IF a skip-specific hook with "halt_on_failure" set to true returns an error, THEN THE Workflow_Engine SHALL abort the skip operation, leave the workflow at the current status, and return an error indicating which hook failed
7. IF a skip is requested and no subsequent non-skipped status exists in the sequence, THEN THE Workflow_Engine SHALL reject the skip request and return an error indicating no valid next status is available

### Requirement 11: Lock Status

**User Story:** As a workflow administrator, I want to lock a specific status to prevent any further actions, so that I can freeze workflow progress at a specific point.

#### Acceptance Criteria

1. WHEN a workflow administrator requests to lock a status, THE Workflow_Engine SHALL set that status to a locked state and return a confirmation indicating the status is now locked
2. WHILE a status is locked, THE Workflow_Engine SHALL reject all transition requests to or from that status and return an error indication specifying that the status is locked
3. WHILE a status is locked, THE Workflow_Engine SHALL reject all modification requests on that status, including renaming, deletion, and metadata changes, and return an error indication specifying that the status is locked
4. WHEN a status is locked, THE Workflow_Engine SHALL execute lock-specific hooks after the lock state is applied
5. IF a lock-specific hook fails during execution, THEN THE Workflow_Engine SHALL retain the locked state and return an error indication describing the hook failure
6. WHEN a workflow administrator requests to unlock a status, THE Workflow_Engine SHALL restore that status to normal operation, re-enabling transitions and modifications, and return a confirmation indicating the status is now unlocked
7. IF a lock operation is requested on a status that is already locked, THEN THE Workflow_Engine SHALL return an error indication specifying that the status is already locked
8. IF an unlock operation is requested on a status that is not locked, THEN THE Workflow_Engine SHALL return an error indication specifying that the status is not currently locked

### Requirement 12: Self-Healing Logic and Validation

**User Story:** As a workflow designer, I want the engine to detect missing logic, ambiguities, and configuration gaps, so that I can address issues before they cause runtime failures.

#### Acceptance Criteria

1. WHEN a workflow configuration is submitted, THE Workflow_Engine SHALL validate all transition paths for reachability by verifying that every non-initial status has at least one incoming transition path from the initial status
2. WHEN a workflow configuration is submitted, THE Workflow_Engine SHALL detect and report each status that has no outgoing transitions and is not designated as a terminal status
3. WHEN a workflow configuration is submitted, THE Workflow_Engine SHALL detect and report any rejection action that resolves to more than one possible target status without a deterministic selection rule
4. IF one or more validation issues are detected, THEN THE Workflow_Engine SHALL return a structured diagnostic report containing, for each issue: the issue type, the affected status identifier, and a description of the resolution action
5. WHEN a workflow configuration is submitted, THE Workflow_Engine SHALL detect circular auto-move chains by traversing auto-move sequences up to a maximum depth of 50 steps and reporting any chain that revisits a previously visited status
6. IF validation completes with no issues detected, THEN THE Workflow_Engine SHALL return a response indicating the configuration is valid

### Requirement 13: Reusable Flow Templates

**User Story:** As a workflow designer, I want to define reusable flow templates that can be composed together, so that I can build complex workflows from pre-built components.

#### Acceptance Criteria

1. THE Workflow_Engine SHALL support creation of named flow templates, where each template defines an ordered status sequence of 2 to 50 statuses, allowed transitions between those statuses, and configuration parameters such as initial status and terminal statuses
2. THE Workflow_Engine SHALL enforce unique template names, rejecting creation of a template whose name matches an existing template name
3. THE Workflow_Engine SHALL support composing 2 to 20 flow templates into a single workflow by defining connection points where a terminal status of one template maps to an initial status of another template
4. WHEN flow templates are composed, THE Workflow_Engine SHALL validate that every non-terminal status in the combined workflow has at least one outgoing transition and that no unreachable statuses exist, and SHALL reject the composition if validation fails with an error indicating which statuses violate the constraint
5. THE Workflow_Engine SHALL support instantiation of a flow template or a composed workflow into a running workflow instance, starting at the defined initial status
6. WHEN a flow template is modified, THE Workflow_Engine SHALL not affect already-instantiated workflow instances, which SHALL continue operating on the template definition as it existed at instantiation time

### Requirement 14: Action Hooks

**User Story:** As a workflow designer, I want to define custom actions that execute at specific workflow events, so that I can integrate business logic with status changes.

#### Acceptance Criteria

1. THE Workflow_Engine SHALL support registration of up to 20 hook functions per event for the following events: on_transition, on_lock, on_skip, on_unlock, on_auto_move, on_reject
2. WHEN a workflow event occurs, THE Workflow_Engine SHALL execute all registered hooks for that event in registration order
3. IF a hook execution fails by returning an error or exceeding a configured timeout (default: 30 seconds), THEN THE Workflow_Engine SHALL evaluate the hook's "halt_on_failure" flag: if true, halt the operation and return an error; if false (default), log the failure including the hook identifier and error detail, and continue executing remaining hooks
4. WHEN a hook is invoked, THE Workflow_Engine SHALL pass event context containing source status, target status, actor identifier, timestamp, and a metadata map to the hook function
5. THE Workflow_Engine SHALL support both synchronous and asynchronous hook execution modes, configurable per individual hook at registration time
6. THE Workflow_Engine SHALL support deregistration of a previously registered hook by its identifier, removing it from the execution list for its associated event
7. IF the maximum number of hooks (20) is already registered for an event, THEN THE Workflow_Engine SHALL reject the registration and return an error indicating the hook limit has been reached

### Requirement 15: Status Metadata

**User Story:** As a workflow consumer, I want to query the operational state of any status, so that I can understand the current workflow context and history.

#### Acceptance Criteria

1. THE Workflow_Engine SHALL maintain metadata for each status including the following boolean fields: is_skipped, is_auto_actioned, is_disabled, is_locked, and is_disabled_for_use_case, where is_disabled_for_use_case is associated with a use-case identifier
2. WHEN a status is created, THE Workflow_Engine SHALL initialize all metadata boolean fields to false with no associated timestamp
3. WHEN a status operational state changes (any metadata boolean field transitions from false to true or true to false), THE Workflow_Engine SHALL update the corresponding metadata field value and record a UTC timestamp of the change
4. WHEN status metadata is queried by status identifier, THE Workflow_Engine SHALL return all metadata boolean fields, their current values, the associated use-case identifier for is_disabled_for_use_case, and the timestamp of the most recent change for each field
5. IF status metadata is queried for a status identifier that does not exist, THEN THE Workflow_Engine SHALL return an error indication that the status was not found
6. WHEN statuses are filtered by metadata state, THE Workflow_Engine SHALL return all statuses matching the specified metadata field value, supporting filtering by one metadata field per query
7. IF a filter query specifies a metadata field that does not exist, THEN THE Workflow_Engine SHALL return an error indication that the filter field is invalid

### Requirement 16: Flexible Flow Composition

**User Story:** As a workflow designer, I want to compose workflows with different status subsets from the available statuses, so that I can create tailored workflows for different use cases.

#### Acceptance Criteria

1. THE Workflow_Engine SHALL allow workflow creation with any subset of at least 2 statuses selected from the available statuses, provided in the order that defines the workflow progression
2. WHEN a workflow is created, THE Workflow_Engine SHALL validate that the selected subset contains at least 2 statuses, includes no duplicates, and designates the first status in the provided order as the start status and the last status as the end status
3. WHEN a workflow is created with a valid subset of statuses, THE Workflow_Engine SHALL automatically configure transitions between each status and its immediate successor in the user-provided order
4. THE Workflow_Engine SHALL support multiple concurrent workflow instances, each with independent status compositions that do not interfere with one another
5. IF the selected subset fails validation, THEN THE Workflow_Engine SHALL reject the workflow creation request and return an error indication specifying which validation rule was violated
6. IF the selected subset contains a status not present in the available statuses, THEN THE Workflow_Engine SHALL reject the workflow creation request and return an error indication identifying the unrecognized status

### Requirement 17: Logic Restriction and Ambiguity Prevention

**User Story:** As a workflow designer, I want the engine to enforce logical constraints and prevent ambiguous configurations, so that workflows behave predictably.

#### Acceptance Criteria

1. WHEN a workflow configuration is submitted for validation, THE Workflow_Engine SHALL reject configurations where a status defines a forward transition targeting itself
2. WHEN a workflow configuration is submitted for validation, THE Workflow_Engine SHALL reject configurations where a rejection target equals the source status
3. WHEN a workflow configuration is submitted for validation, THE Workflow_Engine SHALL reject configurations that create transition cycles where no status in the cycle has a transition leading to a status outside the cycle
4. IF a configuration violates any constraint defined in criteria 1, 2, 3, or 5, THEN THE Workflow_Engine SHALL return an error response identifying the violated constraint and the affected status names involved in the violation
5. THE Workflow_Engine SHALL enforce that each status has at most one default forward transition and at most one default backward transition
6. IF a configuration contains multiple constraint violations, THEN THE Workflow_Engine SHALL report all detected violations in a single error response rather than stopping at the first violation

### Requirement 18: Storage Interface

**User Story:** As a consumer of the workflow engine, I want the engine to define storage interfaces that I can implement, so that I can persist workflow state, configurations, and transition history using my preferred storage backend.

#### Acceptance Criteria

1. THE Workflow_Engine SHALL define a Repository interface for persisting and retrieving workflow configurations, including status sequences, roles, transition rules, and hook registrations
2. THE Workflow_Engine SHALL define a Repository interface for persisting and retrieving workflow instance state, including current status, metadata, and active item positions
3. THE Workflow_Engine SHALL define a Repository interface for persisting and retrieving transition history records, including timestamp, actor, source status, target status, and event type
4. THE Workflow_Engine SHALL not include a built-in storage implementation, requiring consumers to provide their own implementation of the defined interfaces
5. THE Workflow_Engine SHALL validate that a storage implementation is provided at engine initialization time, and SHALL return an error if any required interface is not implemented
6. THE Workflow_Engine SHALL define all Repository interfaces using Go interface types, enabling consumers to implement them with any storage backend (database, file system, in-memory, etc.)
