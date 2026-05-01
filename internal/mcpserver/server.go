package mcpserver

import (
	"github.com/WillScott73/dawarich-mcp/internal/dawarich/client"
	"github.com/WillScott73/dawarich-mcp/internal/dawarich/tools"
	"github.com/mark3labs/mcp-go/server"
)

// New creates and configures the MCP server instance.
func New(c *client.Client) *server.MCPServer {
	s := server.NewMCPServer(
		"dawarich-mcp",
		"1.0.0",
		server.WithTitle("Dawarich"),
		server.WithDescription("MCP server for Dawarich location history, timeline, and export queries."),
		server.WithInstructions(`Use this server for Dawarich history and analytics.
- Start with health and statistics to confirm the service and understand the dataset size.
- Prefer list tools before point, track, visit, batch, or export lookups so you can narrow the query first.
- Keep requests read-oriented unless the workflow explicitly needs an export or other service action.
- When exploring a timeline, keep the date or range as specific as possible.`),
	)

	tools.Register(s, c)

	return s
}
