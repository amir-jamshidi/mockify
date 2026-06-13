package server

import (
	"encoding/json"
	"fmt"
	"io"
	"mockify/internal/config"
	"mockify/internal/template"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
)

var activeScenario = "normal"
var activeScenarioMu sync.RWMutex

func SetScenario(s string) {
	activeScenarioMu.Lock()
	activeScenario = s
	activeScenarioMu.Unlock()
}

func SetScenatio(s string) {
	SetScenario(s)
}

func GetScenario() string {
	activeScenarioMu.RLock()
	defer activeScenarioMu.RUnlock()
	return activeScenario
}

func makeHandler(route config.Route, configDir string, globalDelay int) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		dealy := route.Delay
		if dealy == 0 {
			dealy = globalDelay
		}

		scenario := GetScenario()

		if scenario == "slow" && dealy < 1500 {
			dealy = 1500
		}

		if dealy > 0 {
			time.Sleep(time.Duration(dealy) * time.Millisecond)
		}

		response := route.Response
		if scenario != "normal" && route.Scenario != nil {
			if scenarioResp, ok := route.Scenario[scenario]; ok {
				response = scenarioResp
			}
		}

		ctx := buildContext(r)

		var bodyData interface{}

		if response.File != "" {
			filePath := response.File
			if !filepath.IsAbs(filePath) {
				filePath = filepath.Join(configDir, filePath)
			}
			fileBytes, err := os.ReadFile(filePath)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error":"could not read file: %s"}`, err.Error()), http.StatusInternalServerError)
				return
			}
			var fileData interface{}
			if err := json.Unmarshal(fileBytes, &fileData); err != nil {
				http.Error(w, fmt.Sprintf(`{"error":"invalid JSON in file: %s"}`, err.Error()), http.StatusInternalServerError)
				return
			}
			bodyData = template.Resolve(fileData, ctx)
		} else {
			bodyData = template.Resolve(response.Body, ctx)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(route.Status)

		if err := json.NewEncoder(w).Encode(bodyData); err != nil {
			fmt.Printf("  [error] failed to encode response: %v\n", err)
		}

	}

}

func buildContext(r *http.Request) *template.Context {

	params := map[string]string{}
	if chiCtx := chi.RouteContext(r.Context()); chiCtx != nil {
		for i, key := range chiCtx.URLParams.Keys {
			if i < len(chiCtx.URLParams.Values) {
				params[key] = chiCtx.URLParams.Values[i]
			}
		}
	}

	query := map[string]string{}

	for k, v := range r.URL.Query() {
		if len(v) > 0 {
			query[k] = v[0]
		}
	}

	headers := map[string]string{}
	for k, v := range r.Header {
		if len(v) > 0 {
			headers[strings.ToLower(k)] = v[0]
		}
	}

	var body map[string]interface{}
	if r.Body != nil {
		bodyBytes, err := io.ReadAll(r.Body)
		if err == nil && len(bodyBytes) > 0 {
			body = template.ParseJSONBody(bodyBytes)
		}
	}

	return &template.Context{
		Params:  params,
		Query:   query,
		Headers: headers,
		Body:    body,
	}
}
