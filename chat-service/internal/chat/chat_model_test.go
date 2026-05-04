package chat

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChatValidate(t *testing.T) {
	tests := []struct {
		name    string
		chat    *Chat
		wantErr error
	}{
		{
			name: "direct chat without name should be valid",
			chat: &Chat{
				Type: ChatDirect,
				Name: nil,
			},
			wantErr: nil,
		},
		{
			name: "group chat without name should return ErrNameRequired",
			chat: &Chat{
				Type: ChatGroup,
				Name: nil,
			},
			wantErr: ErrNameRequired,
		},
		{
			name: "group chat with valid name should be valid",
			chat: &Chat{
				Type: ChatGroup,
				Name: stringPtr("Test Group"),
			},
			wantErr: nil,
		},
		{
			name: "chat with name exceeding 255 characters should return ErrNameTooLong",
			chat: &Chat{
				Type: ChatGroup,
				Name: stringPtr("a" + string(make([]byte, 255))),
			},
			wantErr: ErrNameTooLong,
		},
		{
			name: "chat with name exactly 255 characters should be valid",
			chat: &Chat{
				Type: ChatGroup,
				Name: stringPtr(string(make([]byte, 255))),
			},
			wantErr: nil,
		},
		{
			name: "direct chat with name should be valid",
			chat: &Chat{
				Type: ChatDirect,
				Name: stringPtr("Direct Chat"),
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.chat.Validate()
			assert.Equal(t, tt.wantErr, err)
		})
	}
}

func stringPtr(s string) *string {
	return &s
}
