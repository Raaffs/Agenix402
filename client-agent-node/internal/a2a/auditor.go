package a2a

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

// AuditRequest is the request body sent to an auditor node's /audit endpoint.
// It embeds ServerReply so its fields are marshaled flat alongside account,
// matching the auditor-node contract.
type AuditRequest struct {
	Account string `json:"account"`
	ServerReply
}

// AuditResponse is the response returned by an auditor node's /audit endpoint.
type AuditResponse struct {
	Verified          bool   `json:"verified"`
	Score             int64  `json:"score,omitempty"`
	OnChainPubKeyHash string `json:"onChainPubKeyHash,omitempty"`
	OnChainSigHash    string `json:"onChainSigHash,omitempty"`
	RebuiltSigHash    string `json:"rebuiltSigHash,omitempty"`
	Error             string `json:"error,omitempty"`
}

// ForwardServerReplyToAuditor forwards one server reply and an account address
// to an auditor node's POST /audit endpoint.
func ForwardServerReplyToAuditor(ctx context.Context, httpClient *http.Client, auditorURL string, account string, reply ServerReply) (AuditResponse, error) {
	if httpClient == nil {
		httpClient = &http.Client{}
	}

	body, err := json.Marshal(AuditRequest{
		Account:     account,
		ServerReply: reply,
	})
	if err != nil {
		return AuditResponse{}, fmt.Errorf("marshal audit request: %w", err)
	}

	endpoint := strings.TrimRight(auditorURL, "/") + "/audit"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return AuditResponse{}, fmt.Errorf("build audit request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return AuditResponse{}, fmt.Errorf("send audit request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return AuditResponse{}, fmt.Errorf("read audit response: %w", err)
	}

	var out AuditResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return AuditResponse{}, fmt.Errorf("audit request failed with status %d: %s", resp.StatusCode, string(respBody))
		}
		return AuditResponse{}, fmt.Errorf("decode audit response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if out.Error != "" {
			return out, fmt.Errorf("audit request failed with status %d: %s", resp.StatusCode, out.Error)
		}
		return out, fmt.Errorf("audit request failed with status %d", resp.StatusCode)
	}

	return out, nil
}

// ForwardServerReplyToAuditors forwards the server reply to multiple auditor
// nodes concurrently and returns each auditor's response.
func ForwardServerReplyToAuditors(ctx context.Context, httpClient *http.Client, auditorURLs []string, account string, reply ServerReply) ([]AuditResponse, error) {
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	if len(auditorURLs) == 0 {
		return nil, fmt.Errorf("no auditor URLs provided")
	}

	type auditorResult struct {
		idx int
		res AuditResponse
		err error
	}

	results := make([]auditorResult, len(auditorURLs))
	var wg sync.WaitGroup
	for i, url := range auditorURLs {
		wg.Add(1)
		go func(idx int, u string) {
			defer wg.Done()
			res, err := ForwardServerReplyToAuditor(ctx, httpClient, u, account, reply)
			results[idx] = auditorResult{idx: idx, res: res, err: err}
		}(i, url)
	}
	wg.Wait()

	out := make([]AuditResponse, 0, len(auditorURLs))
	for _, r := range results {
		if r.err != nil {
			out = append(out, AuditResponse{Verified: false, Error: r.err.Error()})
			continue
		}
		out = append(out, r.res)
	}
	return out, nil
}

// AggregateAuditResponses combines multiple auditor responses into a single
// verdict: verified only when every auditor verified without error; score is
// the average of the individual scores.
func AggregateAuditResponses(responses []AuditResponse) AuditResponse {
	if len(responses) == 0 {
		return AuditResponse{Verified: false, Error: "no auditor responses"}
	}

	verified := true
	var total int64
	count := 0
	for _, r := range responses {
		if r.Error != "" || !r.Verified {
			verified = false
			continue
		}
		total += r.Score
		count++
	}

	var score int64
	if count > 0 {
		score = total / int64(count)
	}
	return AuditResponse{Verified: verified, Score: score}
}
