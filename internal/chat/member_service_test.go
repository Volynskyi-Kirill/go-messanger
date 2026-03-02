package chat

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockMemberRepo struct {
	mock.Mock
}

type mockChatRepo struct {
	mock.Mock
}

func (m *mockMemberRepo) AddMemberToChat(member *ChatMember) error {
	args := m.Called(member)
	return args.Error(0)
}

func (m *mockMemberRepo) FindChatMembers(chatID uuid.UUID) ([]*ChatMember, error) {
	args := m.Called(chatID)
	var members []*ChatMember
	if args.Get(0) != nil {
		members = args.Get(0).([]*ChatMember)
	}

	return members, args.Error(1)
}

func (m *mockMemberRepo) FindChatMember(chatID uuid.UUID, userID uuid.UUID) (*ChatMember, error) {
	args := m.Called(chatID, userID)
	var member *ChatMember
	if args.Get(0) != nil {
		member = args.Get(0).(*ChatMember)
	}

	return member, args.Error(1)
}

func (m *mockChatRepo) FindByID(id uuid.UUID) (*Chat, error) {
	args := m.Called(id)
	var chat *Chat
	if args.Get(0) != nil {
		chat = args.Get(0).(*Chat)
	}
	return chat, args.Error(1)
}

func (m *mockChatRepo) FindByName(name string) ([]*Chat, error)  { return nil, nil }
func (m *mockChatRepo) FindByUser(id uuid.UUID) ([]*Chat, error) { return nil, nil }
func (m *mockChatRepo) Create(c *Chat) (*Chat, error)            { return nil, nil }
func (m *mockChatRepo) DeleteByID(id uuid.UUID) error            { return nil }

func TestAddMemberToChat(t *testing.T) {
	testCases := []struct {
		testName string
		setup    func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, requesterID uuid.UUID, userToAddID uuid.UUID)
		wantErr  error
	}{
		{
			testName: "Direct chat is not allowed",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, requesterID uuid.UUID, userToAddID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatDirect}, nil).Once()
			},
			wantErr: ErrAddMemberToDirectChat,
		},
		{
			testName: "Requester is not a chat member",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, requesterID uuid.UUID, userToAddID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatGroup}, nil).Once()
				memberRepo.On("FindChatMember", chatID, requesterID).Return(nil, ErrChatMemberNotFound).Once()
			},
			wantErr: ErrRequesterNotFound,
		},
		{
			testName: "Requester is not admin",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, requesterID uuid.UUID, userToAddID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatGroup}, nil).Once()
				memberRepo.On("FindChatMember", chatID, requesterID).Return(&ChatMember{ChatID: chatID, UserID: requesterID, Role: ChatMemberRole}, nil).Once()
			},
			wantErr: ErrNotAdmin,
		},
		{
			testName: "User already in chat",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, requesterID uuid.UUID, userToAddID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatGroup}, nil).Once()
				memberRepo.On("FindChatMember", chatID, requesterID).Return(&ChatMember{ChatID: chatID, UserID: requesterID, Role: ChatAdminRole}, nil).Once()
				memberRepo.On("FindChatMember", chatID, userToAddID).Return(&ChatMember{ChatID: chatID, UserID: userToAddID, Role: ChatMemberRole}, nil).Once()
			},
			wantErr: ErrUserAlreadyChatMember,
		},
		{
			testName: "Success",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, requesterID uuid.UUID, userToAddID uuid.UUID) {
				expectedMembers := []*ChatMember{{ChatID: chatID, UserID: requesterID, Role: ChatAdminRole}, {ChatID: chatID, UserID: userToAddID, Role: ChatMemberRole}}

				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatGroup}, nil).Once()
				memberRepo.On("FindChatMember", chatID, requesterID).Return(&ChatMember{ChatID: chatID, UserID: requesterID, Role: ChatAdminRole}, nil).Once()
				memberRepo.On("FindChatMember", chatID, userToAddID).Return(nil, ErrChatMemberNotFound).Once()
				memberRepo.On("AddMemberToChat", mock.MatchedBy(func(member *ChatMember) bool {
					return member.ChatID == chatID && member.UserID == userToAddID && member.Role == ChatMemberRole
				})).Return(nil).Once()
				memberRepo.On("FindChatMembers", chatID).Return(expectedMembers, nil).Once()
			},
			wantErr: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			memberRepo := &mockMemberRepo{}
			chatRepo := &mockChatRepo{}
			service := NewMemberService(memberRepo, chatRepo)

			chatID := uuid.New()
			requesterID := uuid.New()
			userToAddID := uuid.New()

			input := &AddMemberToChatInput{
				ChatID: chatID,
				UserID: userToAddID,
			}

			tc.setup(memberRepo, chatRepo, chatID, requesterID, userToAddID)

			members, err := service.AddMemberToChat(input, requesterID)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
				assert.Nil(t, members)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, members)
			}

			memberRepo.AssertExpectations(t)
			chatRepo.AssertExpectations(t)
		})
	}
}
