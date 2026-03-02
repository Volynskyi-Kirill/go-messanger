package chat

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

type MemberRepository interface {
	AddMemberToChat(m *ChatMember) error
	FindChatMembers(chatID uuid.UUID) ([]*ChatMember, error)
	FindChatMember(chatID uuid.UUID, userID uuid.UUID) (*ChatMember, error)
}

type MemberService struct {
	memberRepo MemberRepository
	chatRepo   ChatRepository
}

func NewMemberService(m MemberRepository, c ChatRepository) *MemberService {
	return &MemberService{
		memberRepo: m,
		chatRepo:   c,
	}
}

type AddMemberToChatInput struct {
	ChatID uuid.UUID
	UserID uuid.UUID
}

var (
	ErrRequesterNotFound     = errors.New("user who sent the request does not member of chat")
	ErrNotAdmin              = errors.New("Not authorized. Need to be admin")
	ErrUserAlreadyChatMember = errors.New("user already chat member")
	ErrAddMemberToDirectChat = errors.New("can not add new member to direct chat")
)

func (s *MemberService) AddMemberToChat(input *AddMemberToChatInput, RequesterID uuid.UUID) ([]*ChatMember, error) {
	chat, err := s.chatRepo.FindByID(input.ChatID)
	if err != nil {
		return nil, err
	}
	if chat.Type == ChatDirect {
		return nil, ErrAddMemberToDirectChat
	}

	requester, err := s.memberRepo.FindChatMember(input.ChatID, RequesterID)
	if err != nil {
		if errors.Is(err, ErrChatMemberNotFound) {
			return nil, ErrRequesterNotFound
		}
		return nil, err
	}

	if requester.Role != ChatAdminRole {
		return nil, ErrNotAdmin
	}

	userToAdd, err := s.memberRepo.FindChatMember(input.ChatID, input.UserID)
	if userToAdd != nil {
		return nil, ErrUserAlreadyChatMember
	}
	if err != nil {
		if !errors.Is(err, ErrChatMemberNotFound) {
			return nil, err
		}
	}

	newMember := &ChatMember{
		ChatID: input.ChatID,
		UserID: input.UserID,
		Role:   ChatMemberRole,
	}

	err = s.memberRepo.AddMemberToChat(newMember)
	if err != nil {
		return nil, fmt.Errorf("error while creating ChatMember record: %w", err)
	}

	members, err := s.memberRepo.FindChatMembers(input.ChatID)
	if err != nil {
		return nil, fmt.Errorf("error while receiving chat members: %w", err)
	}

	return members, nil
}
