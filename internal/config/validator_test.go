package config

import "testing"

func TestValidateRejectsNilConfig(t *testing.T) {
	err := Validate(nil)
	if err == nil {
		t.Fatal("expected an error for nil config")
	}
}

func TestValidateAcceptsOptionsMethod(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Port: 3001},
		Routes: []Route{
			{
				Path:   "/items",
				Method: "OPTIONS",
				Status: 204,
				Response: RouteResponse{
					Body: map[string]string{"ok": "true"},
				},
			},
		},
	}

	if err := Validate(cfg); err != nil {
		t.Fatalf("expected config to validate, got %v", err)
	}
}
