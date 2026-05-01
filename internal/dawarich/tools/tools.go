package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/WillScott73/dawarich-mcp/internal/dawarich/client"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func Register(s *server.MCPServer, c *client.Client) {
	registerHealthCheck(s, c)
	registerGetStatistics(s, c)
	registerListAreas(s, c)
	registerListVisitedCities(s, c)
	registerListPoints(s, c)
	registerListTracks(s, c)
	registerListVisits(s, c)
	registerListBatches(s, c)
	registerListExports(s, c)
	registerGetTimeline(s, c)
	registerReverseGeocode(s, c)
}

func registerHealthCheck(s *server.MCPServer, c *client.Client) {
	s.AddTool(mcp.NewTool("dawarich_health_check",
		mcp.WithDescription("Check the health and connectivity of the Dawarich API."),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		res, err := c.GetHealth(ctx)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Health check failed: %v", err)), nil
		}

		status, _ := res["status"].(string)
		if status == "ok" {
			return mcp.NewToolResultText("Dawarich API is reachable and healthy."), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf("Dawarich API returned status: %s", status)), nil
	})
}

func registerGetStatistics(s *server.MCPServer, c *client.Client) {
	s.AddTool(mcp.NewTool("dawarich_get_statistics",
		mcp.WithDescription("Get system-wide statistics from Dawarich."),
		mcp.WithString("type", mcp.Description("Type of stats: 'general' (default), 'countries', or 'distance'")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.GetArguments()
		statType, _ := args["type"].(string)

		var res interface{}
		var err error

		switch statType {
		case "countries":
			res, err = c.GetStatsCountries(ctx)
		case "distance":
			res, err = c.GetStatsDistance(ctx)
		default:
			res, err = c.GetStats(ctx)
		}

		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		data, _ := json.MarshalIndent(res, "", "  ")
		return mcp.NewToolResultText(string(data)), nil
	})
}

func registerListAreas(s *server.MCPServer, c *client.Client) {
	s.AddTool(mcp.NewTool("dawarich_list_areas",
		mcp.WithDescription("List all defined areas (geofences) in Dawarich."),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		res, err := c.GetAreas(ctx)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		data, _ := json.MarshalIndent(res, "", "  ")
		return mcp.NewToolResultText(string(data)), nil
	})
}

func registerListVisitedCities(s *server.MCPServer, c *client.Client) {
	s.AddTool(mcp.NewTool("dawarich_list_visited_cities",
		mcp.WithDescription("List visited cities within a time range."),
		mcp.WithString("start_at", mcp.Required(), mcp.Description("Start date (YYYY-MM-DD)")),
		mcp.WithString("end_at", mcp.Required(), mcp.Description("End date (YYYY-MM-DD)")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.GetArguments()
		startAt, _ := args["start_at"].(string)
		endAt, _ := args["end_at"].(string)

		res, err := c.GetVisitedCities(ctx, startAt, endAt)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		data, _ := json.MarshalIndent(res, "", "  ")
		return mcp.NewToolResultText(string(data)), nil
	})
}

func registerListPoints(s *server.MCPServer, c *client.Client) {
	s.AddTool(mcp.NewTool("dawarich_list_points",
		mcp.WithDescription("List location points within a time range."),
		mcp.WithString("start_at", mcp.Description("Start date/time (ISO 8601)")),
		mcp.WithString("end_at", mcp.Description("End date/time (ISO 8601)")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.GetArguments()
		startAt, _ := args["start_at"].(string)
		endAt, _ := args["end_at"].(string)

		res, err := c.GetPoints(ctx, startAt, endAt)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		data, _ := json.MarshalIndent(res, "", "  ")
		return mcp.NewToolResultText(string(data)), nil
	})
}

func registerListTracks(s *server.MCPServer, c *client.Client) {
	s.AddTool(mcp.NewTool("dawarich_list_tracks",
		mcp.WithDescription("List recorded tracks (trips)."),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		res, err := c.GetTracks(ctx)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		data, _ := json.MarshalIndent(res, "", "  ")
		return mcp.NewToolResultText(string(data)), nil
	})
}

func registerListVisits(s *server.MCPServer, c *client.Client) {
	s.AddTool(mcp.NewTool("dawarich_list_visits",
		mcp.WithDescription("List visited places."),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		res, err := c.GetVisits(ctx)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		data, _ := json.MarshalIndent(res, "", "  ")
		return mcp.NewToolResultText(string(data)), nil
	})
}

func registerListBatches(s *server.MCPServer, c *client.Client) {
	s.AddTool(mcp.NewTool("dawarich_list_batches",
		mcp.WithDescription("List import batches and their status."),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		res, err := c.GetBatches(ctx)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		data, _ := json.MarshalIndent(res, "", "  ")
		return mcp.NewToolResultText(string(data)), nil
	})
}

func registerListExports(s *server.MCPServer, c *client.Client) {
	s.AddTool(mcp.NewTool("dawarich_list_exports",
		mcp.WithDescription("List available data exports."),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		res, err := c.GetExports(ctx)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		data, _ := json.MarshalIndent(res, "", "  ")
		return mcp.NewToolResultText(string(data)), nil
	})
}

func registerGetTimeline(s *server.MCPServer, c *client.Client) {
	s.AddTool(mcp.NewTool("dawarich_get_timeline",
		mcp.WithDescription("Get timeline data (visits and tracks) for a specific date."),
		mcp.WithString("date", mcp.Description("Date (YYYY-MM-DD)")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.GetArguments()
		date, _ := args["date"].(string)

		res, err := c.GetTimeline(ctx, date)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		data, _ := json.MarshalIndent(res, "", "  ")
		return mcp.NewToolResultText(string(data)), nil
	})
}

func registerReverseGeocode(s *server.MCPServer, c *client.Client) {
	s.AddTool(mcp.NewTool("dawarich_reverse_geocode",
		mcp.WithDescription("Convert coordinates to a human-readable address using OpenStreetMap."),
		mcp.WithNumber("latitude", mcp.Required(), mcp.Description("Latitude coordinate.")),
		mcp.WithNumber("longitude", mcp.Required(), mcp.Description("Longitude coordinate.")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.GetArguments()
		lat, _ := args["latitude"].(float64)
		lon, _ := args["longitude"].(float64)

		res, err := c.ReverseGeocode(ctx, lat, lon)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		data, _ := json.MarshalIndent(res, "", "  ")
		return mcp.NewToolResultText(string(data)), nil
	})
}
