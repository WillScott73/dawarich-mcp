package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	BaseURL    string
	APIKey     string
	httpClient *http.Client
}

func New(baseURL, apiKey string) *Client {
	if !strings.HasSuffix(baseURL, "/") {
		baseURL += "/"
	}
	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) do(ctx context.Context, method, path string, params map[string]string, body io.Reader) (*http.Response, error) {
	u, err := url.Parse(c.BaseURL + path)
	if err != nil {
		return nil, err
	}

	q := u.Query()
	q.Set("api_key", c.APIKey)
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	return c.httpClient.Do(req)
}

func (c *Client) Get(ctx context.Context, path string, params map[string]string, target interface{}) error {
	resp, err := c.do(ctx, http.MethodGet, path, params, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error (%s): %s", resp.Status, string(body))
	}

	return json.NewDecoder(resp.Body).Decode(target)
}

func (c *Client) GetHealth(ctx context.Context) (map[string]interface{}, error) {
	var result map[string]interface{}
	err := c.Get(ctx, "health", nil, &result)
	return result, err
}

func (c *Client) GetStats(ctx context.Context) (interface{}, error) {
	var result interface{}
	err := c.Get(ctx, "stats", nil, &result)
	return result, err
}

func (c *Client) GetStatsCountries(ctx context.Context) (interface{}, error) {
	var result interface{}
	err := c.Get(ctx, "stats/countries", nil, &result)
	return result, err
}

func (c *Client) GetStatsDistance(ctx context.Context) (interface{}, error) {
	var result interface{}
	err := c.Get(ctx, "stats/distance", nil, &result)
	return result, err
}

func (c *Client) GetAreas(ctx context.Context) (interface{}, error) {
	var result interface{}
	err := c.Get(ctx, "areas", nil, &result)
	return result, err
}

func (c *Client) GetVisitedCities(ctx context.Context, startAt, endAt string) (interface{}, error) {
	params := map[string]string{
		"start_at": startAt,
		"end_at":   endAt,
	}
	var result interface{}
	err := c.Get(ctx, "countries/visited_cities", params, &result)
	return result, err
}

func (c *Client) GetPoints(ctx context.Context, startAt, endAt string) (interface{}, error) {
	params := make(map[string]string)
	if startAt != "" {
		params["start_at"] = startAt
	}
	if endAt != "" {
		params["end_at"] = endAt
	}
	var result interface{}
	err := c.Get(ctx, "points", params, &result)
	return result, err
}

func (c *Client) GetTracks(ctx context.Context) (interface{}, error) {
	var result interface{}
	err := c.Get(ctx, "tracks", nil, &result)
	return result, err
}

func (c *Client) GetVisits(ctx context.Context) (interface{}, error) {
	var result interface{}
	err := c.Get(ctx, "visits", nil, &result)
	return result, err
}

func (c *Client) GetBatches(ctx context.Context) (interface{}, error) {
	var result interface{}
	err := c.Get(ctx, "batches", nil, &result)
	return result, err
}

func (c *Client) GetExports(ctx context.Context) (interface{}, error) {
	var result interface{}
	err := c.Get(ctx, "exports", nil, &result)
	return result, err
}

func (c *Client) GetTimeline(ctx context.Context, date string) (interface{}, error) {
	params := make(map[string]string)
	if date != "" {
		params["date"] = date
	}
	var result interface{}
	err := c.Get(ctx, "timeline", params, &result)
	return result, err
}

func (c *Client) ReverseGeocode(ctx context.Context, lat, lon float64) (map[string]interface{}, error) {
	u := fmt.Sprintf("https://nominatim.openstreetmap.org/reverse?lat=%f&lon=%f&format=json", lat, lon)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "WillScott73-Homelab-MCP/1.0")

	cleanClient := &http.Client{Timeout: 10 * time.Second}
	resp, err := cleanClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("OSM error (%s): %s", resp.Status, string(body))
	}

	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	return result, err
}
