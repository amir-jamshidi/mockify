# Mockify

Mockify is a lightweight mock API server for frontend development. Define endpoints in a YAML or JSON config file, return static JSON or file-backed responses, and use template placeholders to generate dynamic payloads.

## Features

- Define routes in YAML or JSON.
- Serve responses from inline JSON or external JSON files.
- Template response values with request data, timestamps, UUIDs, and fake data.
- Apply per-route delays or a global server delay.
- Switch response scenarios at startup or at runtime.
- Hot reload the config file on changes.
- Optional CORS support.
- Built-in health and scenario endpoints.

## Requirements

- Go `1.25.7` or compatible

## Quick Start

Run the bundled example config:

```bash
go run . start --config example/mock.yaml
```

Or build a binary first:

```bash
go build -o mockify
./mockify start --config example/mock.yaml
```

## CLI

### Command

```bash
mockify start
```

### Flags

- `--config, -c` config file path. Default: `mock.yaml`
- `--port, -p` override the listening port from the config
- `--watch, -w` watch the config file and hot reload on change. Default: `true`
- `--scenario, -s` initial scenario. Default: `normal`

### Examples

```bash
mockify start --config mock.yaml
mockify start --config mock.json --port 4000
mockify start --config mock.yaml --watch=false
mockify start --config mock.json --scenario error
```

## Configuration

Mockify loads either YAML or JSON. A config has a `server` section and a list of `routes`.

```yaml
server:
  port: 3001
  delay: 100
  cors: true
  base: /api

routes:
  - path: /users
    method: GET
    status: 200
    response:
      file: ./data/users.json

  - path: /users/:id
    method: GET
    status: 200
    response:
      body:
        id: "{{param.id}}"
        name: "{{fake.name}}"
        email: "{{fake.email}}"
        createdAt: "{{iso_date}}"
    scenario:
      error:
        body:
          error: "User not found"
          code: 404
```

### Server settings

- `port` listening port. Default: `3001`
- `delay` global delay in milliseconds applied to routes without their own delay
- `cors` enables permissive CORS headers
- `base` prefix added to every route path, for example `/api`

### Route settings

- `path` route path. Parameter segments use `:name`, for example `/users/:id`
- `method` HTTP method. Supported methods are `GET`, `POST`, `PUT`, `PATCH`, and `DELETE`
- `status` response status code. Default: `200`
- `delay` route-specific delay in milliseconds
- `response.body` inline JSON response
- `response.file` JSON file to load relative to the config file directory
- `scenario` alternate response bodies keyed by scenario name

## Template Placeholders

Response bodies and file-backed JSON support string placeholders.

### Request data

- `{{param.name}}` path parameter
- `{{query.name}}` query parameter
- `{{body.name}}` JSON request body field
- `{{header.name}}` request header

### Built-ins

- `{{timestamp}}` Unix timestamp
- `{{iso_date}}` current UTC time in RFC3339 format
- `{{uuid}}` random UUID
- `{{random_int}}` random integer

### Fake data

- `{{fake.name}}`
- `{{fake.email}}`
- `{{fake.phone}}`
- `{{fake.uuid}}`
- `{{fake.bool}}`
- `{{fake.int}}`
- `{{fake.price}}`
- `{{fake.url}}`
- `{{fake.avatar}}`
- `{{fake.color}}`
- `{{fake.lorem}}`

## Special Endpoints

These endpoints are always available:

- `GET /__mockify/health`
- `POST /__mockify/scenario/{name}`

The scenario endpoint changes the active scenario at runtime. Example:

```bash
curl -X POST http://localhost:3001/__mockify/scenario/error
```

## Example Project Layout

The repository includes a ready-to-run example:

- `example/mock.yaml`
- `example/data/users.json`
- `example/data/products.json`

The sample config uses `./data/...` paths, which are resolved relative to the config file location, so `go run . start --config example/mock.yaml` works from the repository root.

## Runtime Notes

- Hot reload is enabled by default when you start the server.
- If a config change fails validation, the watcher logs the error and keeps the previous server running.
- When `scenario=slow`, route delays are forced to at least `1500ms`.

## Project Structure

- `cmd/` Cobra CLI commands
- `internal/config/` config loading and validation
- `internal/server/` router, handlers, logging, and HTTP server lifecycle
- `internal/template/` placeholder resolution and fake data generation
- `internal/watcher/` config file hot reload support
- `scripts/` utility scripts, including the cross-platform output builder
- `example/` sample config and JSON data

## Build Outputs

To generate the platform-specific binaries for later `npx` packaging, run:

```bash
./scripts/build-outputs.sh
```

The script writes binaries to `outputs/` using this layout:

- `outputs/linux-amd64/mockify`
- `outputs/linux-arm64/mockify`
- `outputs/darwin-amd64/mockify`
- `outputs/darwin-arm64/mockify`
- `outputs/windows-amd64/mockify.exe`
- `outputs/windows-arm64/mockify.exe`

Each binary is built with `CGO_ENABLED=0`, so the outputs are intended for the pure-Go code path used by this project.

## AI Prompt Template

Copy the prompt below into an AI tool, replace the bracketed sections with your own requirements, and ask it to return either a `.json` or `.yaml` file as the final output.

```text
You are helping me create a Mockify configuration file.

Generate a complete and valid Mockify config in either YAML or JSON format.

Requirements:
- Project description: [describe the app, domain, or product]
- Base path: [for example /api]
- Server port: [for example 3001]
- Global delay: [for example 100]
- CORS enabled: [true or false]
- Scenario names: [for example normal, error, slow]
- Routes I need:
  [list each route with method, path, status code, response shape, delays, and scenario variants]
- File-backed responses:
  [list any routes that should load JSON from files]
- Dynamic placeholders:
  [list any placeholders you want to use, such as {{param.id}}, {{query.page}}, {{body.name}}, {{uuid}}, {{fake.email}}]

Rules:
- Return only the final config file content.
- Make it valid YAML or valid JSON, not both.
- Include every route I requested.
- Use Mockify's supported keys: server, routes, response.body, response.file, scenario, path, method, status, delay.
- Keep the config realistic and ready to run.
- If any requirement is ambiguous, make a reasonable assumption and keep the output consistent.

Output:
- Return the final `.yaml` or `.json` file content only, with no explanation.
```

## License

No license file is present in this repository yet.
