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
	)

	tools.Register(s, c)

	return s
}
