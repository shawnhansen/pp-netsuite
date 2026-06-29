package netsuite

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/shawnhansen/pp-netsuite/internal/config"
	"github.com/shawnhansen/pp-netsuite/internal/safety"
)

const maxSuiteQLPageSize = 1000

// Retry policy for unattended runs: NetSuite throttles SuiteQL under
// concurrency governance, so a lone 429/5xx must not kill a scheduled pull.
const (
	maxAttempts = 4
	baseBackoff = 500 * time.Millisecond
	maxBackoff  = 8 * time.Second
)

var retryableStatus = map[int]bool{429: true, 500: true, 502: true, 503: true, 504: true}

type Client struct {
	baseURL     string
	credentials Credentials
	httpClient  *http.Client
	userAgent   string
}

type QueryOptions struct {
	Limit    int
	Offset   int
	PageSize int
}

type QueryMeta struct {
	RowsReturned int  `json:"rows_returned"`
	Limit        int  `json:"limit"`
	Offset       int  `json:"offset"`
	PageSize     int  `json:"page_size"`
	HasMore      bool `json:"has_more"`
}

type APIError struct {
	StatusCode int
	Body       string
}

func (e APIError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("NetSuite returned HTTP %d", e.StatusCode)
	}
	return fmt.Sprintf("NetSuite returned HTTP %d: %s", e.StatusCode, strings.TrimSpace(e.Body))
}

func New(cfg config.Config, version string) *Client {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	return &Client{
		baseURL: strings.TrimRight(cfg.RESTBaseURL, "/"),
		credentials: Credentials{
			AccountID:      cfg.AccountID,
			ConsumerKey:    cfg.ConsumerKey,
			ConsumerSecret: cfg.ConsumerSecret,
			TokenID:        cfg.TokenID,
			TokenSecret:    cfg.TokenSecret,
		},
		httpClient: &http.Client{Timeout: timeout},
		userAgent:  "pp-netsuite/" + version,
	}
}

func (c *Client) Query(ctx context.Context, sql string, opts QueryOptions) ([]map[string]any, QueryMeta, error) {
	limit := opts.Limit
	if limit <= 0 {
		limit = maxSuiteQLPageSize
	}
	pageSize := opts.PageSize
	if pageSize <= 0 || pageSize > maxSuiteQLPageSize {
		pageSize = maxSuiteQLPageSize
	}
	offset := opts.Offset
	if offset < 0 {
		offset = 0
	}

	normalizedSQL := safety.NormalizeSQL(sql)
	rows := make([]map[string]any, 0, min(limit, pageSize))
	hasMore := false

	for len(rows) < limit {
		currentLimit := min(pageSize, limit-len(rows))
		page, more, err := c.queryPage(ctx, normalizedSQL, currentLimit, offset)
		if err != nil {
			return rows, QueryMeta{}, err
		}
		rows = append(rows, page...)
		hasMore = more
		if !more || len(page) == 0 {
			break
		}
		offset += currentLimit
	}

	return rows, QueryMeta{
		RowsReturned: len(rows),
		Limit:        limit,
		Offset:       opts.Offset,
		PageSize:     pageSize,
		HasMore:      hasMore && len(rows) >= limit,
	}, nil
}

func (c *Client) queryPage(ctx context.Context, sql string, limit int, offset int) ([]map[string]any, bool, error) {
	endpoint, err := url.Parse(c.baseURL + "/query/v1/suiteql")
	if err != nil {
		return nil, false, err
	}
	query := endpoint.Query()
	query.Set("limit", fmt.Sprintf("%d", limit))
	query.Set("offset", fmt.Sprintf("%d", offset))
	endpoint.RawQuery = query.Encode()

	body, err := json.Marshal(map[string]string{"q": sql})
	if err != nil {
		return nil, false, err
	}

	respBody, err := c.do(ctx, http.MethodPost, endpoint.String(), body, map[string]string{
		"Content-Type": "application/json",
		"Prefer":       "transient",
	})
	if err != nil {
		return nil, false, err
	}

	var decoded struct {
		Items   []map[string]any `json:"items"`
		HasMore bool             `json:"hasMore"`
	}
	if err := json.Unmarshal(respBody, &decoded); err != nil {
		return nil, false, err
	}
	return decoded.Items, decoded.HasMore, nil
}

func (c *Client) GetJSON(ctx context.Context, path string, query url.Values, accept string) (map[string]any, error) {
	endpoint, err := url.Parse(c.baseURL + "/" + strings.TrimLeft(path, "/"))
	if err != nil {
		return nil, err
	}
	if query != nil {
		endpoint.RawQuery = query.Encode()
	}

	headers := map[string]string{}
	if accept != "" {
		headers["Accept"] = accept
	}
	respBody, err := c.do(ctx, http.MethodGet, endpoint.String(), nil, headers)
	if err != nil {
		return nil, err
	}

	var decoded map[string]any
	if err := json.Unmarshal(respBody, &decoded); err != nil {
		return nil, err
	}
	return decoded, nil
}

// do issues an HTTP request with bounded retry on 429/5xx/network errors,
// honoring Retry-After. Each attempt rebuilds and re-signs the request so a
// retry gets a fresh OAuth nonce/timestamp (NetSuite rejects reused nonces).
func (c *Client) do(ctx context.Context, method, rawURL string, body []byte, headers map[string]string) ([]byte, error) {
	var lastErr error
	var retryAfter time.Duration

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt, retryAfter)):
			}
		}

		var reader io.Reader
		if body != nil {
			reader = bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(ctx, method, rawURL, reader)
		if err != nil {
			return nil, err
		}
		for key, value := range headers {
			req.Header.Set(key, value)
		}
		req.Header.Set("User-Agent", c.userAgent)
		if err := signRequest(req, c.credentials); err != nil {
			return nil, err
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			lastErr = err
			retryAfter = 0
			continue
		}

		respBody, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			retryAfter = 0
			continue
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return respBody, nil
		}

		apiErr := APIError{StatusCode: resp.StatusCode, Body: summarizeErrorBody(respBody)}
		if retryableStatus[resp.StatusCode] && attempt < maxAttempts-1 {
			lastErr = apiErr
			retryAfter = parseRetryAfter(resp.Header.Get("Retry-After"))
			continue
		}
		return nil, apiErr
	}
	return nil, lastErr
}

func backoff(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		return min64(retryAfter, maxBackoff)
	}
	wait := baseBackoff << (attempt - 1) // attempt >= 1 when this is called
	if wait > maxBackoff {
		wait = maxBackoff
	}
	return wait + time.Duration(rand.Int63n(int64(baseBackoff))) // jitter
}

func parseRetryAfter(value string) time.Duration {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	if seconds, err := strconv.Atoi(value); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second
	}
	return 0
}

func min64(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}

func summarizeErrorBody(body []byte) string {
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err == nil {
		if details, ok := decoded["o:errorDetails"].([]any); ok && len(details) > 0 {
			parts := make([]string, 0, len(details))
			for _, detail := range details {
				if item, ok := detail.(map[string]any); ok {
					if value, ok := item["detail"].(string); ok {
						parts = append(parts, value)
					} else if value, ok := item["message"].(string); ok {
						parts = append(parts, value)
					}
				}
			}
			if len(parts) > 0 {
				return strings.Join(parts, "; ")
			}
		}
		if title, ok := decoded["title"].(string); ok {
			return title
		}
	}
	text := string(body)
	if len(text) > 800 {
		return text[:800]
	}
	return text
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
