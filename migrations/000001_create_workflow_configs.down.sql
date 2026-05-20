-- Drop triggers
DROP TRIGGER IF EXISTS update_flow_templates_updated_at ON flow_templates;
DROP TRIGGER IF EXISTS update_workflow_instances_updated_at ON workflow_instances;
DROP TRIGGER IF EXISTS update_workflow_configs_updated_at ON workflow_configs;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop tables (order matters due to foreign keys)
DROP TABLE IF EXISTS transition_history;
DROP TABLE IF EXISTS flow_templates;
DROP TABLE IF EXISTS workflow_instances;
DROP TABLE IF EXISTS workflow_configs;
