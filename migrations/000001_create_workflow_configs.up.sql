-- Workflow configurations table
CREATE TABLE IF NOT EXISTS workflow_configs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL UNIQUE,
    statuses JSONB NOT NULL DEFAULT '[]',
    visibility_permissions JSONB NOT NULL DEFAULT '[]',
    role_status_map JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for name lookups
CREATE INDEX idx_workflow_configs_name ON workflow_configs(name);

-- Workflow instances table
CREATE TABLE IF NOT EXISTS workflow_instances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    config_id UUID NOT NULL REFERENCES workflow_configs(id) ON DELETE CASCADE,
    current_status VARCHAR(255) NOT NULL,
    status_metadata JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for config lookups
CREATE INDEX idx_workflow_instances_config_id ON workflow_instances(config_id);
CREATE INDEX idx_workflow_instances_current_status ON workflow_instances(current_status);

-- Transition history table
CREATE TABLE IF NOT EXISTS transition_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID NOT NULL REFERENCES workflow_instances(id) ON DELETE CASCADE,
    source_status VARCHAR(255) NOT NULL,
    target_status VARCHAR(255) NOT NULL,
    actor VARCHAR(255) NOT NULL,
    direction SMALLINT NOT NULL DEFAULT 0,
    event_type VARCHAR(50) NOT NULL DEFAULT 'manual',
    context JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes for history queries
CREATE INDEX idx_transition_history_workflow_id ON transition_history(workflow_id);
CREATE INDEX idx_transition_history_source_status ON transition_history(source_status);
CREATE INDEX idx_transition_history_target_status ON transition_history(target_status);
CREATE INDEX idx_transition_history_created_at ON transition_history(created_at DESC);

-- Flow templates table
CREATE TABLE IF NOT EXISTS flow_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL UNIQUE,
    statuses JSONB NOT NULL DEFAULT '[]',
    initial_status VARCHAR(255) NOT NULL,
    terminal_statuses JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for template name lookups
CREATE INDEX idx_flow_templates_name ON flow_templates(name);

-- Updated_at trigger function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Apply updated_at triggers
CREATE TRIGGER update_workflow_configs_updated_at
    BEFORE UPDATE ON workflow_configs
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_workflow_instances_updated_at
    BEFORE UPDATE ON workflow_instances
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_flow_templates_updated_at
    BEFORE UPDATE ON flow_templates
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
