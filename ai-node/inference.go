package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type hfClassificationItem struct {
	Label string  `json:"label"`
	Score float64 `json:"score"`
}

func decodeOrReadImage(raw string) ([]byte, error) {
	if decoded, err := base64.StdEncoding.DecodeString(raw); err == nil && len(decoded) > 0 {
		return decoded, nil
	}
	return os.ReadFile(raw)
}

func formatIsCat(preds []hfClassificationItem) string {
	if len(preds) == 0 {
		return "no (0.00)"
	}
	top := preds[0]
	lbl := strings.ToLower(top.Label)
	ans := "no"
	if strings.Contains(lbl, "cat") && !strings.Contains(lbl, "caterpillar") {
		ans = "yes"
	}
	return fmt.Sprintf("%s (%.2f)", ans, top.Score)
}

func (s *SessionServer) classifyCat(ctx context.Context, input string) (string, error) {
	imgBytes, err := decodeOrReadImage(input)
	if err != nil {
		return "", fmt.Errorf("load image: %w", err)
	}

	url := fmt.Sprintf("https://router.huggingface.co/hf-inference/models/%s", s.hfModel)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(imgBytes))
	if err != nil {
		return "", err
	}
	if s.hfToken != "" {
		req.Header.Set("Authorization", "Bearer "+s.hfToken)
	}
	req.Header.Set("Content-Type", "application/octet-stream")

	resp, err := s.httpCli.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("hf status %d: %s", resp.StatusCode, string(b))
	}

	var preds []hfClassificationItem
	if err := json.NewDecoder(resp.Body).Decode(&preds); err != nil {
		return "", err
	}
	return formatIsCat(preds), nil
}

func (s *SessionServer) sketchyCNN(ctx context.Context, input string) (string, error) {
	_ = ctx
	return fmt.Sprintf("sketchy(%s)", input), nil
}
