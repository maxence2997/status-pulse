package healthcheck

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/maxence2997/status-pulse/internal/domain/entity"
	"github.com/maxence2997/status-pulse/internal/domain/port"
)

const defaultTimeout = 10 * time.Second

type Checker struct {
	client *http.Client
}

func NewChecker(client *http.Client) *Checker {
	if client == nil {
		client = &http.Client{Timeout: defaultTimeout}
	}
	return &Checker{client: client}
}

func (c *Checker) Check(ctx context.Context, domain string, since time.Time) port.HealthCheckResult {
	// Stage 1: basic health check.
	basicURL := fmt.Sprintf("https://%s/health", domain)
	basicStatus, err := c.doGet(ctx, basicURL)
	if err != nil {
		return port.HealthCheckResult{
			BasicStatusCode: 0,
			Error:           fmt.Errorf("basic health check %s: %w", domain, err),
		}
	}

	if basicStatus != http.StatusOK {
		return port.HealthCheckResult{BasicStatusCode: basicStatus}
	}

	// Stage 2: deep health check with ?since= parameter.
	deepURL := fmt.Sprintf("https://%s/health/pulse", domain)
	if !since.IsZero() {
		deepURL += "?since=" + since.Format(time.RFC3339)
	}
	deepResp, err := c.doGetJSON(ctx, deepURL)
	if err != nil {
		// Deep check failure is not fatal — return basic success with error note.
		return port.HealthCheckResult{
			BasicStatusCode: basicStatus,
			Error:           fmt.Errorf("deep health check %s: %w", domain, err),
		}
	}

	return port.HealthCheckResult{
		BasicStatusCode: basicStatus,
		DeepResponse:    deepResp,
	}
}

func (c *Checker) doGet(ctx context.Context, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)

	return resp.StatusCode, nil
}

func (c *Checker) doGetJSON(ctx context.Context, url string) (*entity.DeepHealthResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, resp.Body)
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // 1MB limit
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	var deepResp entity.DeepHealthResponse
	if err := json.Unmarshal(body, &deepResp); err != nil {
		return nil, fmt.Errorf("parse deep health response: %w", err)
	}

	return &deepResp, nil
}
