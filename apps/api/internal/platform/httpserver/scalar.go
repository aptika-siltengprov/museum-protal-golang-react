package httpserver

import (
	"net/http"
	"os"
)

const scalarHTML = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Museum Portal API Docs</title>
  </head>
  <body>
    <script
      id="api-reference"
      data-url="/api/openapi.yaml"
    ></script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
  </body>
</html>
`

// ScalarDocsHandler serves the Scalar interactive API reference UI.
func ScalarDocsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(scalarHTML))
	}
}

// OpenAPISpecHandler serves the raw OpenAPI YAML document from disk.
func OpenAPISpecHandler(specPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile(specPath)
		if err != nil {
			WriteProblem(w, ProblemDetails{
				Type:     "https://museum-portal.local/problems/spec-not-found",
				Title:    "OpenAPI Specification Unavailable",
				Status:   http.StatusNotFound,
				Detail:   "Could not read OpenAPI specification file.",
				Instance: r.URL.Path,
			})
			return
		}
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}
