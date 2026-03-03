package chat

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrChatMemberNotFound = errors.New("chat member not found")
)

type memberRepository struct {
	db *gorm.DB
}

func NewMemberRepository(db *gorm.DB) *memberRepository {
	return &memberRepository{db: db}
}

func (r *memberRepository) AddMemberToChat(m *ChatMember) error {
	return r.db.Create(m).Error
}

func (r *memberRepository) FindChatMembers(chatID uuid.UUID) ([]*ChatMember, error) {
	var members []*ChatMember

	err := r.db.Where("chat_id = ?", chatID).Preload("User").Find(&members).Error

	return members, err
}

func (r *memberRepository) FindChatMember(chatID uuid.UUID, userID uuid.UUID) (*ChatMember, error) {
	var member ChatMember

	err := r.db.Where("chat_id = ? AND user_id = ?", chatID, userID).First(&member).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrChatMemberNotFound
		}
		return nil, err
	}

	return &member, err
}

func (r *memberRepository) DeleteMemberFromChat(chatID uuid.UUID, userID uuid.UUID) error {
	return r.db.Where("chat_id = ? AND user_id = ?", chatID, userID).Delete(&ChatMember{}).Error
}
