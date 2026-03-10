package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/StradaOne/messenger/internal/chat"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateUnreadCount(t *testing.T) {
	baseURL, db := setupTestServer(t)

	testUsers := CreateTestUsers(t, db)
	sender := testUsers[0]
	receiver := testUsers[1]

	token := CreateJWTToken(t, sender.ID, jwtSecret)
	testChat := CreateTestChat(t, db, "Unread Counter Chat", chat.ChatGroup, sender.ID)

	CreateTestChatMembers(
		t,
		db,
		NewTestChatMember(testChat.ID, sender.ID, chat.ChatAdminRole),
		NewTestChatMember(testChat.ID, receiver.ID, chat.ChatMemberRole),
	)

	var receiverMemberBefore chat.ChatMember
	err := db.First(&receiverMemberBefore, "chat_id = ? AND user_id = ?", testChat.ID, receiver.ID).Error
	require.NoError(t, err)
	assert.EqualValues(t, 0, receiverMemberBefore.UnreadCount)

	requestBody, err := json.Marshal(map[string]string{
		"chat_id": testChat.ID.String(),
		"text":    "Hello from sender",
	})
	require.NoError(t, err)

	req, err := http.NewRequest("POST", baseURL+"/message", bytes.NewBuffer(requestBody))
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := (&http.Client{}).Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var senderMemberAfter chat.ChatMember
	err = db.First(&senderMemberAfter, "chat_id = ? AND user_id = ?", testChat.ID, sender.ID).Error
	require.NoError(t, err)
	assert.EqualValues(t, 0, senderMemberAfter.UnreadCount)

	var receiverMemberAfter chat.ChatMember
	err = db.First(&receiverMemberAfter, "chat_id = ? AND user_id = ?", testChat.ID, receiver.ID).Error
	require.NoError(t, err)
	assert.EqualValues(t, 1, receiverMemberAfter.UnreadCount)
}
