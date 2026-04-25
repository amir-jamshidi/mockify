package server

import (
	"fmt"
	"net/http"
	"time"

	"github.com/fatih/color"
)

type responseWriter struct {
	http.ResponseWriter
	Status int
	Size   int
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{ResponseWriter: w, Status: http.StatusOK}
}

func (r *responseWriter) WriteHeader(status int) {
	r.Status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *responseWriter) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.Size += n
	return n, err
}

func LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := newResponseWriter(w)
		next.ServeHTTP(wrapped, r)
		duration := time.Since(start)

		printLog(r.Method, r.URL.Path, wrapped.Status, duration)
	})
}

func printLog(method string, path string, status int, duration time.Duration) {
	methodColor := methodColorFn(method)
	statusColor := statusColorFn(status)
	durationStr := formatDuration(duration)

	fmt.Printf("  %s  %-35s  %s  %s\n",
		methodColor(fmt.Sprintf("%-7s", method)),
		path,
		statusColor(fmt.Sprintf("%d", status)),
		color.New(color.FgHiBlack).Sprintf("%s", durationStr),
	)
}

func methodColorFn(method string) func(a ...interface{}) string {
	switch method {
	case "GET":
		return color.New(color.FgHiCyan, color.Bold).SprintFunc()
	case "POST":
		return color.New(color.FgHiGreen, color.Bold).SprintFunc()
	case "PUT", "PATCH":
		return color.New(color.FgHiYellow, color.Bold).SprintFunc()
	case "DELETE":
		return color.New(color.FgHiRed, color.Bold).SprintFunc()
	default:
		return color.New(color.FgWhite).SprintFunc()
	}
}

func statusColorFn(status int) func(a ...interface{}) string {
	switch {
	case status >= 500:
		return color.New(color.FgHiRed, color.Bold).SprintFunc()
	case status >= 400:
		return color.New(color.FgHiYellow, color.Bold).SprintFunc()
	case status >= 300:
		return color.New(color.FgHiCyan).SprintFunc()
	default:
		return color.New(color.FgHiGreen).SprintFunc()
	}
}

func formatDuration(d time.Duration) string {
	ms := float64(d) / float64(time.Millisecond)
	if ms >= 1000 {
		return fmt.Sprintf("⚠  %.0fms", ms)
	}
	return fmt.Sprintf("%.0fms", ms)
}

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
