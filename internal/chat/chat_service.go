package chat

import (
	"github.com/google/uuid"
)

type ChatRepository interface {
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

type Service struct {
	repo       ChatRepository
	memberRepo MemberRepository
}

func NewService(repo ChatRepository, memberRepo MemberRepository) *Service {
	return &Service{
		repo:       repo,
		memberRepo: memberRepo,
	}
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

//TODO: after task-b will be finished: POST /api/chats/:chat_id/read - add publish message.read to RabbitMQ for direct chat

func (s *Service) DeleteByID(chatID uuid.UUID) error {
	return s.repo.DeleteByID(chatID)
}
