package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProcessURL(t *testing.T) {
	tests := []struct {
		name           string
		payload        URLRequest
		expectedStatus int
		expectedURL    string
	}{
		{
			name: "Valid - all",
			payload: URLRequest{
				URL:       "https://MYFOOD.com/food-EXPeriences?query=abc/",
				Operation: "all",
			},
			expectedStatus: http.StatusOK,
			expectedURL:    "https://www.myfood.com/food-experiences",
		},
		{
			name: "Valid - canonical",
			payload: URLRequest{
				URL:       "https://myfood.com/FOOD-EXPeriences/?query=abc",
				Operation: "canonical",
			},
			expectedStatus: http.StatusOK,
			expectedURL:    "https://myfood.com/FOOD-EXPeriences",
		},
		{
			name: "Valid - redirection",
			payload: URLRequest{
				URL:       "https://MYFOOD.com/FOOD-EXPeriences/?q=1",
				Operation: "redirection",
			},
			expectedStatus: http.StatusOK,
			expectedURL:    "https://www.myfood.com/food-experiences?q=1", // ✅ Fix here
		},		
		{
			name: "Invalid operation",
			payload: URLRequest{
				URL:       "https://MYFOOD.com",
				Operation: "invalid",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid JSON",
			payload:        URLRequest{}, // will send raw garbage instead
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Invalid URL",
			payload: URLRequest{
				URL:       "::not-a-url::",
				Operation: "all",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Missing URL field",
			payload: URLRequest{
				URL:       "",
				Operation: "all",
			},
			expectedStatus: http.StatusBadRequest,
		},		
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var req *http.Request
			var err error

			if tc.name == "Invalid JSON" {
				req = httptest.NewRequest("POST", "/process-url", bytes.NewBuffer([]byte("this-is-not-json")))
			} else {
				body, _ := json.Marshal(tc.payload)
				req = httptest.NewRequest("POST", "/process-url", bytes.NewBuffer(body))
			}

			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(ProcessURL)
			handler.ServeHTTP(rr, req)

			if rr.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d", tc.expectedStatus, rr.Code)
			}

			if tc.expectedStatus == http.StatusOK && tc.expectedURL != "" {
				var response URLResponse
				err = json.Unmarshal(rr.Body.Bytes(), &response)
				if err != nil {
					t.Errorf("Failed to parse response JSON: %v", err)
				}
				if response.ProcessedURL != tc.expectedURL {
					t.Errorf("Expected URL %s, got %s", tc.expectedURL, response.ProcessedURL)
				}
			}
		})
	}
}
