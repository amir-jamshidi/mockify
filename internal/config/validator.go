package config

import (
	"fmt"
	"strings"
)

var validMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true, "OPTIONS": true,
}

type ValidationError struct {
	Errors []string
}

func (e *ValidationError) Error() string {
	return "config validation failed: \n - " + strings.Join(e.Errors, "\n -")
}

func Validate(cfg *Config) error {
	if cfg == nil {
		return &ValidationError{Errors: []string{"config is nil"}}
	}

	var errs []string

	if cfg.Server.Port < 1 || cfg.Server.Port > 65535 {
		errs = append(errs, fmt.Sprintf("invalid port %d", cfg.Server.Port))
	}

	if len(cfg.Routes) == 0 {
		errs = append(errs, "no routes defined")
	}

	seen := map[string]bool{}

	for i, r := range cfg.Routes {
		prefix := fmt.Sprintf("route[%d] %s %s", i, r.Method, r.Path)
		if r.Path == "" {
			errs = append(errs, fmt.Sprintf("route[%d]: path is required", i))
		}

		if !validMethods[r.Method] {
			errs = append(errs, fmt.Sprintf("%s: invalid method '%s'", prefix, r.Method))
		}

		if r.Status < 100 || r.Status > 599 {
			errs = append(errs, fmt.Sprintf("%s: invalid status code %d", prefix, r.Status))
		}

		if r.Response.Body == nil && r.Response.File == "" {
			errs = append(errs, fmt.Sprintf("%s: must have either response.body or response.file", prefix))
		}

		key := r.Method + ":" + r.Path

		if seen[key] {
			errs = append(errs, fmt.Sprintf("duplicate route %s %s", r.Method, r.Path))
		}
		seen[key] = true
	}

	if len(errs) > 0 {
		return &ValidationError{Errors: errs}
	}

	return nil
}
