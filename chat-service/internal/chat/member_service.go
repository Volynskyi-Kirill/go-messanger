package chat

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var (
	ErrRequesterNotFound          = errors.New("requester is not a member of this chat")
	ErrUserNotChatMember          = errors.New("user is not a member of this chat")
	ErrNotAdmin                   = errors.New("user is not an admin")
	ErrUserAlreadyChatMember      = errors.New("user is already a member of this chat")
	ErrAddMemberToDirectChat      = errors.New("cannot add member to direct chat")
	ErrDeletingChatCreator        = errors.New("cannot delete chat creator")
	ErrLeaveFromDirectChat        = errors.New("cannot leave direct chat, you can only delete it")
	ErrPromoteMemberOnlyGroupChat = errors.New("can only promote members in group chats")
	ErrMemberAlreadyAdmin         = errors.New("user is already an admin")
)

type MemberRepository interface {
	AddMemberToChat(m *ChatMember) error
	FindChatMembers(chatID uuid.UUID) ([]*ChatMember, error)
	FindChatMember(chatID uuid.UUID, userID uuid.UUID) (*ChatMember, error)
	FindAllAdmins(chatID uuid.UUID) ([]*ChatMember, error)
	FindFirstNotAdminMember(chatID uuid.UUID) (*ChatMember, error)
	GetAmountChatMembers(chatID uuid.UUID) (int64, error)
	Update(m *ChatMember) error
	UpdateUnreadCount(chatID, senderID uuid.UUID) error
	ResetUnreadCount(chatID, userID uuid.UUID) error
	DeleteMemberFromChat(chatID uuid.UUID, userID uuid.UUID) error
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

func (s *MemberService) AddMemberToChat(input *AddMemberToChatInput, requesterID uuid.UUID) ([]*ChatMember, error) {
	chat, err := s.chatRepo.FindByID(input.ChatID)
	if err != nil {
		return nil, err
	}
	if chat.Type == ChatDirect {
		return nil, ErrAddMemberToDirectChat
	}

	err = s.chatMemberMustBeAdmin(input.ChatID, requesterID)
	if err != nil {
		return nil, err
	}

	userToAdd, err := s.memberRepo.FindChatMember(input.ChatID, input.UserID)
	if userToAdd != nil {
		return nil, ErrUserAlreadyChatMember
	}
	if err != nil && !errors.Is(err, ErrChatMemberNotFound) {
		return nil, err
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

func (s *MemberService) GetChatMembersByChatID(chatID uuid.UUID) ([]*ChatMember, error) {
	return s.memberRepo.FindChatMembers(chatID)
}

func (s *MemberService) DeleteMemberFromChat(chatID uuid.UUID, userID uuid.UUID, requesterID uuid.UUID) error {
	chat, err := s.chatRepo.FindByID(chatID)
	if err != nil {
		return err
	}

	if chat.CreatorID == userID {
		return ErrDeletingChatCreator
	}

	err = s.chatMemberMustBeAdmin(chatID, requesterID)
	if err != nil {
		return err
	}

	return s.memberRepo.DeleteMemberFromChat(chatID, userID)
}

func (s *MemberService) LeaveFromChat(chatID uuid.UUID, userID uuid.UUID) error {
	chat, err := s.chatRepo.FindByID(chatID)
	if err != nil {
		return err
	}
	if chat.Type == ChatDirect {
		return ErrLeaveFromDirectChat
	}

	amountChatMembers, err := s.memberRepo.GetAmountChatMembers(chatID)
	if err != nil {
		return err
	}
	if amountChatMembers == 1 {
		//TODO: transaction? (later)
		err := s.memberRepo.DeleteMemberFromChat(chatID, userID)
		if err != nil {
			return err
		}
		return s.chatRepo.DeleteByID(chatID)
	}

	admins, err := s.memberRepo.FindAllAdmins(chatID)
	if err != nil {
		return err
	}
	if len(admins) == 1 && admins[0].UserID == userID {
		member, err := s.memberRepo.FindFirstNotAdminMember(chatID)
		if err != nil {
			return err
		}
		member.Role = ChatAdminRole
		err = s.memberRepo.Update(member)
		if err != nil {
			return err
		}
	}

	return s.memberRepo.DeleteMemberFromChat(chatID, userID)
}

func (s *MemberService) PromoteToAdmin(chatID, memberID, requesterID uuid.UUID) (*ChatMember, error) {
	err := s.chatMemberMustBeAdmin(chatID, requesterID)
	if err != nil {
		return nil, err
	}

	chat, err := s.chatRepo.FindByID(chatID)
	if err != nil {
		return nil, err
	}
	if chat.Type != ChatGroup {
		return nil, ErrPromoteMemberOnlyGroupChat
	}

	member, err := s.memberRepo.FindChatMember(chatID, memberID)
	if err != nil {
		return nil, err
	}
	if member.Role == ChatAdminRole {
		return nil, ErrMemberAlreadyAdmin
	}

	member.Role = ChatAdminRole
	err = s.memberRepo.Update(member)

	return member, err
}

func (s *MemberService) IsChatMember(chatID, userID uuid.UUID) (bool, error) {
	_, err := s.chatRepo.FindByID(chatID)
	if err != nil {
		return false, err
	}

	_, err = s.memberRepo.FindChatMember(chatID, userID)
	if err != nil {
		if errors.Is(err, ErrChatMemberNotFound) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (s *MemberService) chatMemberMustBeAdmin(chatID, requesterID uuid.UUID) error {
	requester, err := s.memberRepo.FindChatMember(chatID, requesterID)
	if err != nil {
		if errors.Is(err, ErrChatMemberNotFound) {
			return ErrRequesterNotFound
		}
		return err
	}

	if requester.Role != ChatAdminRole {
		return ErrNotAdmin
	}

	return nil
}
