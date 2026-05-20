package domain

import "fmt"

// ErrorCode categorizes workflow errors.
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
	ErrRejectNotAllowed
	ErrRejectRoleDenied
	ErrInvalidRejectionTarget
)

// WorkflowError is the standard error type returned by the engine.
type WorkflowError struct {
	Code     ErrorCode
	Message  string
	StatusID StatusID
	Role     RoleID
	Details  map[string]string
}

func (e *WorkflowError) Error() string {
	if e.StatusID != "" {
		return fmt.Sprintf("[%d] %s (status: %s)", e.Code, e.Message, e.StatusID)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// NewWorkflowError creates a new WorkflowError.
func NewWorkflowError(code ErrorCode, message string) *WorkflowError {
	return &WorkflowError{
		Code:    code,
		Message: message,
	}
}

// WithStatus adds a status ID to the error.
func (e *WorkflowError) WithStatus(id StatusID) *WorkflowError {
	e.StatusID = id
	return e
}

// WithRole adds a role to the error.
func (e *WorkflowError) WithRole(role RoleID) *WorkflowError {
	e.Role = role
	return e
}

// WithDetails adds details to the error.
func (e *WorkflowError) WithDetails(details map[string]string) *WorkflowError {
	e.Details = details
	return e
}
