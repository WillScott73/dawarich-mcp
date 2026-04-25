# Dawarich MCP

MCP server for [Dawarich](https://github.com/Freikin/dawarich) location tracking service.

## Features

- **Read-only tools**:
  - `dawarich_health_check`: Check API connectivity.
  - `dawarich_get_statistics`: Get system-wide stats (general, countries, distance).
  - `dawarich_list_areas`: Geofence retrieval.
  - `dawarich_list_visited_cities`: Historical city data.
  - `dawarich_list_points`: Raw location point retrieval.
  - `dawarich_list_tracks`: List recorded tracks (trips).
  - `dawarich_list_visits`: List visited places.
  - `dawarich_list_batches`: List import batches.
  - `dawarich_list_exports`: List available data exports.
  - `dawarich_get_timeline`: Get full timeline data for a specific date.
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
go build -trimpath -ldflags="-s -w" -o bin/dawarich-mcp ./cmd/dawarich-mcp

# Run in stdio mode
DAWARICH_API_KEY=your_key ./bin/dawarich-mcp

# Run in http mode
DAWARICH_API_KEY=your_key DAWARICH_MCP_TRANSPORT=http ./bin/dawarich-mcp
```

## Releases

Tagged releases publish raw binaries for `mcpctl install-latest`:

- Linux: `dawarich-mcp`
- Windows: `dawarich-mcp.exe`

Latest download URLs:

https://github.com/WillScott73/dawarich-mcp/releases/latest/download/dawarich-mcp

https://github.com/WillScott73/dawarich-mcp/releases/latest/download/dawarich-mcp.exe
