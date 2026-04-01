package e2e

//
//import (
//	"net/http"
//	"testing"
//
//	"github.com/StradaOne/messenger/gateway/internal/chat"
//	"github.com/stretchr/testify/assert"
//	"github.com/stretchr/testify/require"
//)
//
//func TestChatSoftDelete(t *testing.T) {
//	baseURL, db := setupTestServer(t)
//
//	users := CreateTestUsers(t, db)
//	token := CreateJWTToken(t, users[0].ID, jwtSecret)
//	testChat := CreateTestChat(t, db, "Test Chat", chat.ChatGroup, users[0].ID)
//
//	client := &http.Client{}
//
//	t.Run("Chat exists before delete", func(t *testing.T) {
//		req, err := http.NewRequest("GET", baseURL+"/chats/"+testChat.ID.String(), nil)
//		require.NoError(t, err)
//		req.Header.Set("Authorization", "Bearer "+token)
//
//		resp, err := client.Do(req)
//		require.NoError(t, err)
//		defer resp.Body.Close()
//
//		assert.Equal(t, http.StatusOK, resp.StatusCode)
//	})
//
//	t.Run("Delete chat returns OK", func(t *testing.T) {
//		req, err := http.NewRequest("DELETE", baseURL+"/chats/"+testChat.ID.String(), nil)
//		require.NoError(t, err)
//		req.Header.Set("Authorization", "Bearer "+token)
//
//		resp, err := client.Do(req)
//		require.NoError(t, err)
//		defer resp.Body.Close()
//
//		assert.Equal(t, http.StatusOK, resp.StatusCode)
//	})
//
//	t.Run("Chat not found after soft delete", func(t *testing.T) {
//		req, err := http.NewRequest("GET", baseURL+"/chats/"+testChat.ID.String(), nil)
//		require.NoError(t, err)
//		req.Header.Set("Authorization", "Bearer "+token)
//
//		resp, err := client.Do(req)
//		require.NoError(t, err)
//		defer resp.Body.Close()
//
//		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
//	})
//
//	t.Run("Chat exists in DB with Unscoped", func(t *testing.T) {
//		var found chat.Chat
//		err := db.Unscoped().First(&found, "id = ?", testChat.ID).Error
//		require.NoError(t, err)
//
//		assert.Equal(t, testChat.ID, found.ID)
//		assert.True(t, found.DeletedAt.Valid, "deleted_at should be set")
//	})
//}
