package message

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestRepository_Search(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn:                 db,
		PreferSimpleProtocol: true,
	}), &gorm.Config{})
	assert.NoError(t, err)

	repo := NewRepository(gormDB)

	memberID := uuid.New()
	senderID := uuid.New()
	chatID := uuid.New()
	messageID := uuid.New()
	createdAt := time.Now().Add(-time.Minute).UTC()
	query := "TeSt"

	// Main query must search only in member chats, use ILIKE, and exclude soft-deleted messages.
	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT "messages"."id","messages"."chat_id","messages"."user_id","messages"."text","messages"."is_read","messages"."edited","messages"."deleted_at","messages"."created_at","messages"."updated_at","messages"."reply_to_id" FROM "messages" JOIN chat_members ON chat_members.chat_id = messages.chat_id WHERE chat_members.user_id = $1 AND messages.text ILIKE $2 AND "messages"."deleted_at" IS NULL ORDER BY messages.created_at DESC LIMIT $3`,
	)).
		WithArgs(memberID, "%"+query+"%", 50).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"id", "chat_id", "user_id", "text", "is_read", "edited", "deleted_at", "created_at", "updated_at", "reply_to_id",
			}).AddRow(messageID, chatID, senderID, "Hello TeSt", false, false, nil, createdAt, createdAt, nil),
		)

	// Each search result should preload chat info.
	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT * FROM "chats" WHERE "chats"."id" = $1`,
	)).
		WithArgs(chatID).
		WillReturnRows(
			sqlmock.NewRows([]string{"id", "name", "created_at", "updated_at"}).
				AddRow(chatID, "General", createdAt, createdAt),
		)

	// Each search result should preload sender.
	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT * FROM "users" WHERE "users"."id" = $1`,
	)).
		WithArgs(senderID).
		WillReturnRows(
			sqlmock.NewRows([]string{"id", "email", "name", "password_hash", "created_at", "updated_at"}).
				AddRow(senderID, "sender@example.com", "Sender", "hash", createdAt, createdAt),
		)

	res, err := repo.Search(&Search{
		UserID: memberID,
		Query:  query,
	}, time.Time{})
	assert.NoError(t, err)
	assert.Len(t, res, 1)
	if assert.NotNil(t, res[0].User) {
		assert.Equal(t, senderID, res[0].User.ID)
	}
	if assert.NotNil(t, res[0].Chat) {
		assert.Equal(t, chatID, res[0].Chat.ID)
	}

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRepository_Search_WithCreatedAtFilter(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn:                 db,
		PreferSimpleProtocol: true,
	}), &gorm.Config{})
	assert.NoError(t, err)

	repo := NewRepository(gormDB)

	memberID := uuid.New()
	senderID := uuid.New()
	chatID := uuid.New()
	messageID := uuid.New()
	createdAt := time.Now().Add(-time.Hour).UTC()
	filterTime := time.Now().UTC()
	query := "hello"

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT "messages"."id","messages"."chat_id","messages"."user_id","messages"."text","messages"."is_read","messages"."edited","messages"."deleted_at","messages"."created_at","messages"."updated_at","messages"."reply_to_id" FROM "messages" JOIN chat_members ON chat_members.chat_id = messages.chat_id WHERE chat_members.user_id = $1 AND messages.created_at < $2 AND messages.text ILIKE $3 AND "messages"."deleted_at" IS NULL ORDER BY messages.created_at DESC LIMIT $4`,
	)).
		WithArgs(memberID, filterTime, "%"+query+"%", 50).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"id", "chat_id", "user_id", "text", "is_read", "edited", "deleted_at", "created_at", "updated_at", "reply_to_id",
			}).AddRow(messageID, chatID, senderID, "hello world", false, false, nil, createdAt, createdAt, nil),
		)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT * FROM "chats" WHERE "chats"."id" = $1`,
	)).
		WithArgs(chatID).
		WillReturnRows(
			sqlmock.NewRows([]string{"id", "name", "created_at", "updated_at"}).
				AddRow(chatID, "General", createdAt, createdAt),
		)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT * FROM "users" WHERE "users"."id" = $1`,
	)).
		WithArgs(senderID).
		WillReturnRows(
			sqlmock.NewRows([]string{"id", "email", "name", "password_hash", "created_at", "updated_at"}).
				AddRow(senderID, "sender@example.com", "Sender", "hash", createdAt, createdAt),
		)

	res, err := repo.Search(&Search{
		UserID: memberID,
		Query:  query,
	}, filterTime)
	assert.NoError(t, err)
	assert.Len(t, res, 1)
	assert.NoError(t, mock.ExpectationsWereMet())
}
