package domain

import "time"

// FlowTemplate defines a reusable workflow template.
type FlowTemplate struct {
	ID               TemplateID
	Name             string
	Statuses         []StatusConfig // 2-50 statuses
	InitialStatus    StatusID
	TerminalStatuses []StatusID
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// TemplateConnection defines how two templates connect.
type TemplateConnection struct {
	FromTemplate TemplateID
	FromTerminal StatusID
	ToTemplate   TemplateID
	ToInitial    StatusID
}

// ComposedWorkflow represents multiple templates composed together.
type ComposedWorkflow struct {
	Templates   []TemplateID // 2-20 templates
	Connections []TemplateConnection
}
