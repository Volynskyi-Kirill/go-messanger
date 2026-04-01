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

func (r *memberRepository) FindFirstNotAdminMember(chatID uuid.UUID) (*ChatMember, error) {
	var member ChatMember

	err := r.db.Where("chat_id = ? AND role = ?", chatID, ChatMemberRole).First(&member).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrChatMemberNotFound
		}
		return nil, err
	}

	return &member, err
}

func (r *memberRepository) FindAllAdmins(chatID uuid.UUID) ([]*ChatMember, error) {
	var admins []*ChatMember

	err := r.db.Where("chat_id = ? AND role = ?", chatID, ChatAdminRole).Find(&admins).Error

	return admins, err
}

func (r *memberRepository) GetAmountChatMembers(chatID uuid.UUID) (int64, error) {
	var amount int64

	err := r.db.Model(&ChatMember{}).Where("chat_id = ?", chatID).Count(&amount).Error

	return amount, err
}

func (r *memberRepository) Update(m *ChatMember) error {
	return r.db.Save(m).Error
}

func (r *memberRepository) UpdateUnreadCount(chatID, senderID uuid.UUID) error {
	return r.db.Model(&ChatMember{}).
		Where("chat_id = ? AND user_id != ?", chatID, senderID).
		Update("unread_count", gorm.Expr("unread_count + ?", 1)).Error
}

func (r *memberRepository) ResetUnreadCount(chatID, userID uuid.UUID) error {
	return r.db.Model(&ChatMember{}).
		Where("chat_id = ? AND user_id = ?", chatID, userID).
		Update("unread_count", 0).Error
}

func (r *memberRepository) DeleteMemberFromChat(chatID uuid.UUID, userID uuid.UUID) error {
	return r.db.Where("chat_id = ? AND user_id = ?", chatID, userID).Delete(&ChatMember{}).Error
}
