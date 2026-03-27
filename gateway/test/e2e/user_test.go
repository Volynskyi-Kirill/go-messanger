package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/StradaOne/messenger/gateway/internal/user"
	"github.com/stretchr/testify/assert"
)

func TestSearchByName(t *testing.T) {
	baseURL, db := setupTestServer(t)

	testUsers := CreateTestUsers(t, db)
	token := CreateJWTToken(t, testUsers[0].ID, jwtSecret)

	client := &http.Client{}

	tests := []struct {
		name           string
		searchQuery    string
		authToken      string
		expectedStatus int
		expectedCount  int
	}{
		{
			name:           "Search for Alice",
			searchQuery:    "Alic",
			authToken:      token,
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:           "Search for Bob",
			searchQuery:    "Bob",
			authToken:      token,
			expectedStatus: http.StatusOK,
			expectedCount:  1,
		},
		{
			name:           "Search with no results",
			searchQuery:    "Xavier",
			authToken:      token,
			expectedStatus: http.StatusOK,
			expectedCount:  0,
		},
		{
			name:           "Search with too short query",
			searchQuery:    "A",
			authToken:      token,
			expectedStatus: http.StatusBadRequest,
			expectedCount:  0,
		},
		{
			name:           "Search without name parameter",
			searchQuery:    "",
			authToken:      token,
			expectedStatus: http.StatusBadRequest,
			expectedCount:  0,
		},
		{
			name:           "Search without authentication",
			searchQuery:    "Alice",
			authToken:      "",
			expectedStatus: http.StatusUnauthorized,
			expectedCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest("GET", baseURL+"/users/search", nil)
			assert.NoError(t, err, "Failed to create request")

			if tt.searchQuery != "" {
				q := req.URL.Query()
				q.Add("name", tt.searchQuery)
				req.URL.RawQuery = q.Encode()
			}

			if tt.authToken != "" {
				req.Header.Set("Authorization", "Bearer "+tt.authToken)
			}

			resp, err := client.Do(req)
			assert.NoError(t, err, "Failed to make request")
			defer resp.Body.Close()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			if resp.StatusCode == http.StatusOK {
				var result struct {
					Users []*user.User `json:"users"`
				}
				err := json.NewDecoder(resp.Body).Decode(&result)
				assert.NoError(t, err, "Failed to decode response")

				assert.Equal(t, tt.expectedCount, len(result.Users))
			}
		})
	}
}
