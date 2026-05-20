package domain

// DiagnosticReport contains validation results.
type DiagnosticReport struct {
	Valid  bool
	Issues []DiagnosticIssue
}

// DiagnosticIssue represents a single validation problem.
type DiagnosticIssue struct {
	Type        IssueType
	StatusID    StatusID
	Description string
	Resolution  string
}

// IssueType categorizes validation issues.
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
