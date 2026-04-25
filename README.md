# Dawarich MCP

MCP server for [Dawarich](https://github.com/Freikin/dawarich) location tracking service.

## Features

- **Read-only tools**:
  - `dawarich_health_check`: Check API connectivity.
  - `dawarich_get_statistics`: Get system-wide stats.
- **Transports**:
  - `stdio` (default)
  - `http` (SSE)

## Configuration

Environment variables:

- `DAWARICH_BASE_URL`: Base URL of the Dawarich API (default: `https://dawarich.theblueonion.app/api/v1/`).
- `DAWARICH_API_KEY`: Your Dawarich API key.
- `DAWARICH_MCP_TRANSPORT`: `stdio` or `http`.
- `DAWARICH_MCP_PORT`: Port for HTTP transport (default: `8080`).
- `DAWARICH_MCP_HOST`: Bind address for HTTP transport (default: `127.0.0.1`).

## Development

```bash
# Build
go build -o bin/dawarich-mcp ./cmd/dawarich-mcp

# Run in stdio mode
DAWARICH_API_KEY=your_key ./bin/dawarich-mcp

# Run in http mode
DAWARICH_API_KEY=your_key DAWARICH_MCP_TRANSPORT=http ./bin/dawarich-mcp
```
