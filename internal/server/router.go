package server

import (
	"mockify/internal/config"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

func buildRouter(cfg *config.Config, configDir string) http.Handler {
	r := chi.NewRouter()
	// r.Use(LoggerMiddleware)

	if cfg.Server.CORS {
		// r.Use(Cors)
	}

	r.Get("/__mockify/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","mockify":true}`))
	})

	r.Post("/__mockify/scenario/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := chi.URLParam(r, "name")
		SetScenatio(name)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"scenario":"` + name + `"}`))
	})

	base := cfg.Server.Base

	for _, route := range cfg.Routes {

	}

}

func toChiPath(path string) string {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if strings.HasPrefix(part, ":") {
			parts[i] = "{" + path[1:] + "}"
		}
	}
	return strings.Join(parts, "/")
}
