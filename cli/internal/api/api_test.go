package api

import (
	"cicd/cli/internal/config"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCallAPI(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       any
		handler    http.HandlerFunc
		wantErr    bool
		errContain string
	}{
		{
			name:   "successful GET request",
			method: http.MethodGet,
			body:   nil,
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"status":"ok"}`))
			},
		},
		{
			name:   "successful POST with body",
			method: http.MethodPost,
			body:   map[string]string{"key": "value"},
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Content-Type") != "application/json" {
					t.Error("expected Content-Type application/json")
				}

				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"created":true}`))
			},
		},
		{
			name:   "API returns error status",
			method: http.MethodGet,
			body:   nil,
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(`{"error":"bad request"}`))
			},
			wantErr:    true,
			errContain: "API returned status 400",
		},
		{
			name:       "unmarshalable body",
			method:     http.MethodPost,
			body:       make(chan int),
			handler:    func(w http.ResponseWriter, r *http.Request) {},
			wantErr:    true,
			errContain: "failed to marshal request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.handler)
			defer server.Close()

			origURL := config.CONTROL_PLANE_URL
			config.CONTROL_PLANE_URL = server.URL

			defer func() { config.CONTROL_PLANE_URL = origURL }()

			resp, err := CallAPI(tt.method, "/test", tt.body)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if tt.errContain != "" && !contains(err.Error(), tt.errContain) {
					t.Errorf("error %q should contain %q", err.Error(), tt.errContain)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if resp == nil {
				t.Fatal("expected response, got nil")
			}
		})
	}
}

func TestCallAPI_InvalidURL(t *testing.T) {
	origURL := config.CONTROL_PLANE_URL
	config.CONTROL_PLANE_URL = "://invalid"

	defer func() { config.CONTROL_PLANE_URL = origURL }()

	_, err := CallAPI(http.MethodGet, "/test", nil)
	if err == nil || !contains(err.Error(), "failed to create request") {
		t.Errorf("expected 'failed to create request' error, got: %v", err)
	}
}

func TestCallAPI_ConnectionError(t *testing.T) {
	origURL := config.CONTROL_PLANE_URL
	config.CONTROL_PLANE_URL = "http://localhost:99999"

	defer func() { config.CONTROL_PLANE_URL = origURL }()

	_, err := CallAPI(http.MethodGet, "/test", nil)
	if err == nil || !contains(err.Error(), "failed to call API") {
		t.Errorf("expected 'failed to call API' error, got: %v", err)
	}
}

func TestParseResponse(t *testing.T) {
	type Response struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}

	t.Run("successful parse", func(t *testing.T) {
		data := []byte(`{"name":"test","count":42}`)

		result, err := ParseResponse[Response](data)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if result.Name != "test" || result.Count != 42 {
			t.Errorf("got %+v, want {Name:test Count:42}", result)
		}
	})

	t.Run("invalid JSON", func(t *testing.T) {
		data := []byte(`{invalid}`)

		_, err := ParseResponse[Response](data)
		if err == nil || !contains(err.Error(), "failed to parse response") {
			t.Errorf("expected 'failed to parse response' error, got: %v", err)
		}
	})

	t.Run("parse into map", func(t *testing.T) {
		data := []byte(`{"key":"value"}`)

		result, err := ParseResponse[map[string]string](data)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if result["key"] != "value" {
			t.Errorf("got %v, want map[key:value]", result)
		}
	})
}

func TestCallAPI_StatusCodes(t *testing.T) {
	codes := []struct {
		code    int
		wantErr bool
	}{
		{200, false},
		{201, false},
		{299, false},
		{300, true},
		{500, true},
	}

	for _, tc := range codes {
		t.Run(http.StatusText(tc.code), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.code)
				w.Write([]byte(`{}`))
			}))
			defer server.Close()

			origURL := config.CONTROL_PLANE_URL
			config.CONTROL_PLANE_URL = server.URL

			defer func() { config.CONTROL_PLANE_URL = origURL }()

			_, err := CallAPI(http.MethodGet, "/test", nil)
			if tc.wantErr && err == nil {
				t.Error("expected error, got nil")
			}

			if !tc.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && searchString(s, substr)))
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}

	return false
}
