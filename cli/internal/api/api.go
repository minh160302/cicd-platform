package api

import (
	"bytes"
	"cicd/cli/internal/config"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func CallAPI(method, endpoint string, body any) ([]byte, error) {
	var reqBody io.Reader

	url := config.CONTROL_PLANE_URL + endpoint

	if body != nil {
		jsonBytes, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request: %w", err)
		}

		reqBody = bytes.NewBuffer(jsonBytes)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{
		Timeout: config.CONTROL_PLANE_API_TIMEOUT,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}

	defer func() {
		if err := resp.Body.Close(); err != nil {
			fmt.Printf("failed to close response body: %v\n", err)
		}
	}()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(responseBody))
	}

	return responseBody, nil
}

func ParseResponse[T any](data []byte) (T, error) {
	var result T

	err := json.Unmarshal(data, &result)
	if err != nil {
		return result, fmt.Errorf("failed to parse response: %w", err)
	}

	return result, nil
}
