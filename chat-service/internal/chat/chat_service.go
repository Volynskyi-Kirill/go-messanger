package chat

import (
	"context"
	"errors"
	"messenger/shared/rabbitmq/events"

	"github.com/google/uuid"
)

type ChatRepository interface {
	Ping() error
	FindByID(id uuid.UUID) (*Chat, error)
	FindByName(name string) ([]*Chat, error)
	FindByUser(userID uuid.UUID, query string) ([]*Chat, error)
	Create(c *Chat) (*Chat, error)
	DeleteByID(id uuid.UUID) error
}

type CreateChatInput struct {
	Type          ChatType   `json:"type"`
	Name          *string    `json:"name"`
	CreatorID     uuid.UUID  `json:"creator_id"`
	ParticipantID *uuid.UUID `json:"participant_id"`
}

type EventProducer interface {
	Publish(ctx context.Context, routingKey string, event any) error
}

type Service struct {
	repo          ChatRepository
	memberRepo    MemberRepository
	memberService MemberService
	producer      EventProducer
}

var (
	ErrSenderNotFound = errors.New("sender not found in direct chat")
)

func NewService(repo ChatRepository, memberRepo MemberRepository, p EventProducer, memberService MemberService) *Service {
	return &Service{
		repo:          repo,
		memberRepo:    memberRepo,
		producer:      p,
		memberService: memberService,
	}
}

func (s *Service) HealthStatus() string {
	if err := s.repo.Ping(); err != nil {
		return "error"
	}

	return "ok"
}

func (s *Service) GetByID(chatID uuid.UUID) (*Chat, error) {
	return s.repo.FindByID(chatID)
}

func (s *Service) GetByName(name string) ([]*Chat, error) {
	return s.repo.FindByName(name)
}

func (s *Service) SearchByUser(userID uuid.UUID, query string) ([]*Chat, error) {
	return s.repo.FindByUser(userID, query)
}

func (s *Service) Create(input *CreateChatInput) (*Chat, error) {
	c := &Chat{
		Type:      input.Type,
		Name:      input.Name,
		CreatorID: input.CreatorID,
	}

	err := c.Validate()
	if err != nil {
		return nil, err
	}

	if c.Type == ChatDirect {
		if input.ParticipantID == nil {
			return nil, ErrParticipantRequired
		}
		if *input.ParticipantID == input.CreatorID {
			return nil, ErrCannotCreateDirectChatWithSelf
		}
	}

	createdChat, err := s.repo.Create(c)
	if err != nil {
		return nil, err
	}

	//TODO: will be changed in 7-10 task? (fow now: if direct: add 2 members, if admin - add 1 and promote to admin)
	if c.Type == ChatDirect {
		creatorMember := &ChatMember{
			ChatID: createdChat.ID,
			UserID: input.CreatorID,
			Role:   ChatMemberRole,
		}
		if err := s.memberRepo.AddMemberToChat(creatorMember); err != nil {
			return nil, err
		}

		participantMember := &ChatMember{
			ChatID: createdChat.ID,
			UserID: *input.ParticipantID,
			Role:   ChatMemberRole,
		}
		if err := s.memberRepo.AddMemberToChat(participantMember); err != nil {
			return nil, err
		}
	} else if c.Type == ChatGroup {
		ownerMember := &ChatMember{
			ChatID: createdChat.ID,
			UserID: input.CreatorID,
			Role:   ChatAdminRole,
		}
		if err := s.memberRepo.AddMemberToChat(ownerMember); err != nil {
			return nil, err
		}
	}

	return createdChat, nil
}

func (s *Service) DeleteByID(chatID uuid.UUID, requesterID uuid.UUID) error {
	err := s.memberService.chatMemberMustBeAdmin(chatID, requesterID) //TODO: admin? or better only owner?
	if err != nil {
		return err
	}
	return s.repo.DeleteByID(chatID)
}

func (s *Service) Read(ctx context.Context, chatID, userID uuid.UUID) error {
	chat, err := s.repo.FindByID(chatID)
	if err != nil {
		return err
	}

	if chat.Type == ChatDirect {
		// todo
		//if err := s.messageRepo.Read(chatID, userID); err != nil {
		//	return err
		//}
		//TODO handle mark is_read in messege
		if err := s.sendMessageReadEvent(ctx, chatID, userID); err != nil {
			return err
		}
	}

	return s.memberRepo.ResetUnreadCount(chatID, userID)
}

func (s *Service) sendMessageReadEvent(ctx context.Context, chatID uuid.UUID, userID uuid.UUID) error {
	chatMembers, err := s.memberRepo.FindChatMembers(chatID)
	if err != nil {
		return err
	}
	senderID, err := s.getSenderIDFromDirectChat(userID, chatMembers)
	if err != nil {
		return err
	}

	messageRead := events.NewMessageReadEvent(chatID, userID, senderID)
	return s.producer.Publish(ctx, events.MessageReadRoutingKey, messageRead)
}

func (s *Service) getSenderIDFromDirectChat(userID uuid.UUID, chatMembers []*ChatMember) (uuid.UUID, error) {
	for _, m := range chatMembers {
		if m.UserID != userID {
			return m.UserID, nil
		}
	}

	return uuid.UUID{}, ErrSenderNotFound
}
