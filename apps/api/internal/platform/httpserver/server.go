package httpserver

import (
	"log/slog"
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"museum-portal/api/internal/gen/openapi"
)

// Options configures the Chi HTTP router.
type Options struct {
	Logger          *slog.Logger
	SessionManager  *scs.SessionManager
	OpenAPISpecPath string
	StrictServer    openapi.StrictServerInterface
}

// NewRouter builds the Chi router with middleware, Scalar docs, and OpenAPI handlers.
func NewRouter(opts Options) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(SecurityHeaders)
	if opts.Logger != nil {
		r.Use(AccessLogger(opts.Logger))
	}
	r.Use(middleware.Recoverer)
	r.Use(crossOriginProtection().Handler)

	if opts.SessionManager != nil {
		r.Use(opts.SessionManager.LoadAndSave)
	}

	r.Get("/api/openapi.yaml", OpenAPISpecHandler(opts.OpenAPISpecPath))
	r.Get("/api/docs", ScalarDocsHandler())

	apiHandler := openapi.NewStrictHandlerWithOptions(
		opts.StrictServer,
		nil,
		openapi.StrictHTTPServerOptions{
			RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
				WriteProblem(w, ProblemDetails{
					Type:     "https://museum-portal.local/problems/bad-request",
					Title:    "Bad Request",
					Status:   http.StatusBadRequest,
					Detail:   err.Error(),
					Instance: r.URL.Path,
				})
			},
			ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
				if opts.Logger != nil {
					opts.Logger.Error("unhandled api error",
						slog.String("request_id", middleware.GetReqID(r.Context())),
						slog.String("path", r.URL.Path),
						slog.String("error", err.Error()),
					)
				}
				WriteProblem(w, ProblemDetails{
					Type:     "https://museum-portal.local/problems/internal-error",
					Title:    "Internal Server Error",
					Status:   http.StatusInternalServerError,
					Detail:   "An unexpected error occurred.",
					Instance: r.URL.Path,
				})
			},
		},
	)

	r.Route("/api/v1", func(v1 chi.Router) {
		openapi.HandlerFromMux(apiHandler, v1)
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		WriteProblem(w, ProblemDetails{
			Type:     "https://museum-portal.local/problems/not-found",
			Title:    "Not Found",
			Status:   http.StatusNotFound,
			Detail:   "The requested resource was not found.",
			Instance: r.URL.Path,
		})
	})

	return r
}
