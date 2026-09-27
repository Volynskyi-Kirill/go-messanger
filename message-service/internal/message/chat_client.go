package message

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

type ChatClient interface {
	CheckMembership(ctx context.Context, chatID, userID uuid.UUID, authHeader string) error
	GetChatMembers(ctx context.Context, chatID, authHeader string) ([]*ChatMember, error)
}

type ChatHTTPClient struct {
	baseURL string
	client  *http.Client
}

func NewChatHTTPClient(baseURL string, client *http.Client) *ChatHTTPClient {
	return &ChatHTTPClient{
		baseURL: baseURL,
		client:  client,
	}
}

func (c *ChatHTTPClient) CheckMembership(ctx context.Context, chatID, userID uuid.UUID, authHeader string) error {
	url := fmt.Sprintf("%s/api/chats/%s/members/%s/exists", c.baseURL, chatID, userID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("error creating request to check chat membership: %w", err)
	}

	if authHeader != "" {
		req.Header.Set("X-User-ID", authHeader)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request to check chat membership: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusForbidden:
		return ErrUserNotChatMember
	case http.StatusNotFound:
		return ErrChatNotFound
	case http.StatusUnauthorized:
		return ErrUnauthorized
	default:
		return fmt.Errorf("error checking chat membership: unexpected status code %d", resp.StatusCode)
	}
}

func (c *ChatHTTPClient) GetChatMembers(ctx context.Context, chatID, authHeader string) ([]*ChatMember, error) {
	url := fmt.Sprintf("%s/api/chats/%s/members", c.baseURL, chatID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request to get chat members: %w", err)
	}

	if authHeader != "" {
		req.Header.Set("X-User-ID", authHeader)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error checking chat membership: unexpected status code %d", resp.StatusCode)
	}

	var response struct {
		Members []*ChatMember `json:"members"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("error decoding response body: %w", err)
	}

	return response.Members, nil
}
