package config

type Config struct {
	Server ServerConfig
	Routes []Route
}

type ServerConfig struct {
	Port  int    `json:"port" yaml:"port"`
	Delay int    `json:"delay" yaml:"delay"`
	CORS  bool   `json:"cors" yaml:"cors"`
	Base  string `json:"base" yaml:"base"` // => /api
}

type Route struct {
	Path     string `json:"path" yaml:"path"`
	Method   string `json:"method" yaml:"method"`
	Status   int    `json:"status" yaml:"status"`
	Delay    int    `json:"delay" yaml:"delay"`
	Response RouteResponse
	Scenario map[string]RouteResponse
}

type RouteResponse struct {
	Body interface{} `json:"body" yaml:"body"`
	File string      `json:"file" yaml:"file"`
}
