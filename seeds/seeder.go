package seeds

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Run executes all database seeders.
func Run(ctx context.Context, pool *pgxpool.Pool) error {
	seeders := []struct {
		name string
		fn   func(ctx context.Context, pool *pgxpool.Pool) error
	}{
		{"default_workflow_config", seedDefaultWorkflowConfig},
	}

	for _, s := range seeders {
		log.Printf("Running seeder: %s", s.name)
		if err := s.fn(ctx, pool); err != nil {
			return err
		}
	}

	return nil
}

// seedDefaultWorkflowConfig creates a default workflow configuration with
// the standard statuses: due → prepare → review → approve → approved → submit → submitted
func seedDefaultWorkflowConfig(ctx context.Context, pool *pgxpool.Pool) error {
	query := `
		INSERT INTO workflow_configs (name, statuses, role_status_map)
		VALUES ($1, $2, $3)
		ON CONFLICT (name) DO NOTHING
	`

	statuses := `[
		{"id": "due", "position": 0, "role": "data_provider", "reject_allowed": true, "skippable": false, "auto_move_forward": false, "auto_move_backward": false},
		{"id": "prepare", "position": 1, "role": "preparer", "reject_allowed": true, "skippable": false, "auto_move_forward": false, "auto_move_backward": false},
		{"id": "review", "position": 2, "role": "reviewer", "reject_allowed": true, "skippable": false, "auto_move_forward": false, "auto_move_backward": false},
		{"id": "approve", "position": 3, "role": "approver", "reject_allowed": true, "skippable": false, "auto_move_forward": false, "auto_move_backward": false},
		{"id": "approved", "position": 4, "role": "approver", "reject_allowed": true, "skippable": false, "auto_move_forward": false, "auto_move_backward": false},
		{"id": "submit", "position": 5, "role": "submitter", "reject_allowed": true, "skippable": false, "auto_move_forward": false, "auto_move_backward": false},
		{"id": "submitted", "position": 6, "role": "submitter", "reject_allowed": false, "skippable": false, "auto_move_forward": false, "auto_move_backward": false}
	]`

	roleStatusMap := `{
		"data_provider": ["due"],
		"preparer": ["prepare"],
		"reviewer": ["review"],
		"approver": ["approve", "approved"],
		"submitter": ["submit", "submitted"]
	}`

	_, err := pool.Exec(ctx, query, "default_submission_flow", statuses, roleStatusMap)
	return err
}
