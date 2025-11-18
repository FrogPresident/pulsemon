package probe

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"
)

const maxRead = 1 << 20 // 1 MB

func (p *HTTPProbe) Run(ctx context.Context, target Target) (Result, error) {
	result := Result{
		TS:  time.Now(),
		URL: target.URL,
	}
	client := &http.Client{
		Timeout: target.Timeout,
	}
	req, err := http.NewRequestWithContext(ctx, "GET", target.URL, nil)
	if err != nil {
		result.OK = false
		result.Error = err.Error()
		return result, err
	}
	start := time.Now()
	resp, err := client.Do(req)
	result.Latency = time.Since(start).Milliseconds()
	if err != nil {
		result.OK = false
		result.Error = err.Error()
		return result, err
	}
	defer resp.Body.Close()

	result.Status = resp.StatusCode

	ok := resp.StatusCode >= 200 && resp.StatusCode < 400
	matched := false

	if target.Match != "" {
		limited := io.LimitReader(resp.Body, maxRead)
		body, err := io.ReadAll(limited)
		if err != nil {
			result.OK = false
			result.Error = err.Error()
			return result, err
		}
		matched = strings.Contains(string(body), target.Match)
		ok = ok && matched
	}
	result.OK = ok
	result.Matched = matched
	return result, nil
}
