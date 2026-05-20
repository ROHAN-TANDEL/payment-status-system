package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rohantandel/status-workflow-engine/internal/service"
)

// NewRouter creates the HTTP router with all routes registered.
func NewRouter(engine *service.Engine) http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// API v1 routes
	r.Route("/api/v1", func(r chi.Router) {
		// Workflow routes
		r.Route("/workflows", func(r chi.Router) {
			r.Post("/", createWorkflowHandler(engine))
			r.Get("/{workflowID}", getWorkflowHandler(engine))

			// Transition routes
			r.Post("/{workflowID}/move-next", moveNextHandler(engine))
			r.Post("/{workflowID}/move-previous", movePreviousHandler(engine))
			r.Post("/{workflowID}/reject", rejectHandler(engine))

			// Status operations
			r.Post("/{workflowID}/statuses/{statusID}/lock", lockStatusHandler(engine))
			r.Post("/{workflowID}/statuses/{statusID}/unlock", unlockStatusHandler(engine))
			r.Post("/{workflowID}/statuses/{statusID}/skip", skipStatusHandler(engine))

			// Dynamic management
			r.Post("/{workflowID}/statuses", insertStatusHandler(engine))
			r.Delete("/{workflowID}/statuses/{statusID}", removeStatusHandler(engine))

			// Visibility
			r.Get("/{workflowID}/visible-statuses", getVisibleStatusesHandler(engine))

			// Metadata
			r.Get("/{workflowID}/statuses/{statusID}/metadata", getStatusMetadataHandler(engine))
			r.Get("/{workflowID}/statuses/filter", filterByMetadataHandler(engine))

			// Hooks
			r.Post("/{workflowID}/statuses/{statusID}/hooks", registerHookHandler(engine))
			r.Delete("/{workflowID}/statuses/{statusID}/hooks/{hookID}", deregisterHookHandler(engine))
		})

		// Template routes
		r.Route("/templates", func(r chi.Router) {
			r.Post("/", createTemplateHandler(engine))
			r.Get("/", listTemplatesHandler(engine))
			r.Get("/{templateID}", getTemplateHandler(engine))
			r.Post("/compose", composeTemplatesHandler(engine))
			r.Post("/{templateID}/instantiate", instantiateTemplateHandler(engine))
		})

		// Validation
		r.Post("/validate", validateConfigHandler(engine))
	})

	return r
}
