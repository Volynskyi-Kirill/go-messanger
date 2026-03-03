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
	Type      ChatType  `json:"type"`
	Name      *string   `json:"name"`
	CreatorID uuid.UUID `json:"creator_id"`
}

type Service struct {
	repo ChatRepository
}

func NewService(repo ChatRepository) *Service {
	return &Service{repo: repo}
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

	//TODO: if direct - add 2 users to chat_members
	//TODO: if group - add owner and promote to admin to chat_members

	err := c.Validate()
	if err != nil {
		return nil, err
	}

	return s.repo.Create(c)
}

func (s *Service) DeleteByID(chatID uuid.UUID) error {
	return s.repo.DeleteByID(chatID)
}
