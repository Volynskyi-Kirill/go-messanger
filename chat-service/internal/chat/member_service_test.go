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

func (m *mockMemberRepo) DeleteMemberFromChat(chatID uuid.UUID, userID uuid.UUID) error {
	args := m.Called(chatID, userID)
	return args.Error(0)
}

func (m *mockMemberRepo) FindAllAdmins(chatID uuid.UUID) ([]*ChatMember, error) {
	args := m.Called(chatID)
	var admins []*ChatMember
	if args.Get(0) != nil {
		admins = args.Get(0).([]*ChatMember)
	}
	return admins, args.Error(1)
}

func (m *mockMemberRepo) GetAmountChatMembers(chatID uuid.UUID) (int64, error) {
	args := m.Called(chatID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *mockMemberRepo) FindFirstNotAdminMember(chatID uuid.UUID) (*ChatMember, error) {
	args := m.Called(chatID)
	var member *ChatMember
	if args.Get(0) != nil {
		member = args.Get(0).(*ChatMember)
	}
	return member, args.Error(1)
}

func (m *mockMemberRepo) Update(member *ChatMember) error {
	args := m.Called(member)
	return args.Error(0)
}

func (m *mockMemberRepo) UpdateUnreadCount(chatID, senderID uuid.UUID) error {
	return nil
}

func (m *mockMemberRepo) ResetUnreadCount(chatID, userID uuid.UUID) error {
	args := m.Called(chatID, userID)
	return args.Error(0)
}

func (m *mockChatRepo) FindByName(name string) ([]*Chat, error)                { return nil, nil }
func (m *mockChatRepo) FindByUser(id uuid.UUID, query string) ([]*Chat, error) { return nil, nil }
func (m *mockChatRepo) Ping() error {
	args := m.Called()
	return args.Error(0)
}
func (m *mockChatRepo) Create(c *Chat) (*Chat, error) { return nil, nil }
func (m *mockChatRepo) DeleteByID(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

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

func TestMustBeAdmin(t *testing.T) {
	testCases := []struct {
		testName string
		setup    func(memberRepo *mockMemberRepo, chatID uuid.UUID, requesterID uuid.UUID)
		wantErr  error
	}{
		{
			testName: "user not found",
			setup: func(memberRepo *mockMemberRepo, chatID uuid.UUID, requesterID uuid.UUID) {
				memberRepo.On("FindChatMember", chatID, requesterID).Return(nil, ErrChatMemberNotFound).Once()
			},
			wantErr: ErrRequesterNotFound,
		},
		{
			testName: "user not admin",
			setup: func(memberRepo *mockMemberRepo, chatID uuid.UUID, requesterID uuid.UUID) {
				memberRepo.On("FindChatMember", chatID, requesterID).Return(&ChatMember{ChatID: chatID, UserID: requesterID, Role: ChatMemberRole}, nil).Once()
			},
			wantErr: ErrNotAdmin,
		},
		{
			testName: "success, user admin",
			setup: func(memberRepo *mockMemberRepo, chatID uuid.UUID, requesterID uuid.UUID) {
				memberRepo.On("FindChatMember", chatID, requesterID).Return(&ChatMember{ChatID: chatID, UserID: requesterID, Role: ChatAdminRole}, nil).Once()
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

			tc.setup(memberRepo, chatID, requesterID)

			err := service.chatMemberMustBeAdmin(chatID, requesterID)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
			}

			memberRepo.AssertExpectations(t)
		})
	}
}

func TestDeleteMemberFromChat(t *testing.T) {
	testCases := []struct {
		testName string
		setup    func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, memberID uuid.UUID, requesterID uuid.UUID)
		wantErr  error
	}{
		{
			testName: "chat not found",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, memberID uuid.UUID, requesterID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(nil, ErrChatNotFound).Once()
			},
			wantErr: ErrChatNotFound,
		},
		{
			testName: "cannot delete chat creator",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, memberID uuid.UUID, requesterID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatGroup, CreatorID: memberID}, nil).Once()
			},
			wantErr: ErrDeletingChatCreator,
		},
		{
			testName: "requester is not admin",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, memberID uuid.UUID, requesterID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatGroup, CreatorID: uuid.New()}, nil).Once()
				memberRepo.On("FindChatMember", chatID, requesterID).Return(&ChatMember{ChatID: chatID, UserID: requesterID, Role: ChatMemberRole}, nil).Once()
			},
			wantErr: ErrNotAdmin,
		},
		{
			testName: "success",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, memberID uuid.UUID, requesterID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatGroup, CreatorID: uuid.New()}, nil).Once()
				memberRepo.On("FindChatMember", chatID, requesterID).Return(&ChatMember{ChatID: chatID, UserID: requesterID, Role: ChatAdminRole}, nil).Once()
				memberRepo.On("DeleteMemberFromChat", chatID, memberID).Return(nil).Once()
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
			memberID := uuid.New()
			requesterID := uuid.New()

			tc.setup(memberRepo, chatRepo, chatID, memberID, requesterID)

			err := service.DeleteMemberFromChat(chatID, memberID, requesterID)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
			}

			memberRepo.AssertExpectations(t)
			chatRepo.AssertExpectations(t)
		})
	}
}

func TestLeaveFromChat(t *testing.T) {
	testCases := []struct {
		testName string
		setup    func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, userID uuid.UUID)
		wantErr  error
	}{
		{
			testName: "cannot leave from direct chat",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, userID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatDirect}, nil).Once()
			},
			wantErr: ErrLeaveFromDirectChat,
		},
		{
			testName: "last member leaves - chat is deleted",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, userID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatGroup}, nil).Once()
				memberRepo.On("GetAmountChatMembers", chatID).Return(int64(1), nil).Once()
				memberRepo.On("DeleteMemberFromChat", chatID, userID).Return(nil).Once()
				chatRepo.On("DeleteByID", chatID).Return(nil).Once()
			},
			wantErr: nil,
		},
		{
			testName: "last admin leaves - new admin promoted",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, userID uuid.UUID) {
				newAdminID := uuid.New()
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatGroup}, nil).Once()
				memberRepo.On("GetAmountChatMembers", chatID).Return(int64(2), nil).Once()
				memberRepo.On("FindAllAdmins", chatID).Return([]*ChatMember{{ChatID: chatID, UserID: userID, Role: ChatAdminRole}}, nil).Once()
				memberRepo.On("FindFirstNotAdminMember", chatID).Return(&ChatMember{ChatID: chatID, UserID: newAdminID, Role: ChatMemberRole}, nil).Once()
				memberRepo.On("Update", mock.MatchedBy(func(m *ChatMember) bool {
					return m.ChatID == chatID && m.UserID == newAdminID && m.Role == ChatAdminRole
				})).Return(nil).Once()
				memberRepo.On("DeleteMemberFromChat", chatID, userID).Return(nil).Once()
			},
			wantErr: nil,
		},
		{
			testName: "regular member leaves - success",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, userID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatGroup}, nil).Once()
				memberRepo.On("GetAmountChatMembers", chatID).Return(int64(3), nil).Once()
				memberRepo.On("FindAllAdmins", chatID).Return([]*ChatMember{{ChatID: chatID, UserID: uuid.New(), Role: ChatAdminRole}}, nil).Once()
				memberRepo.On("DeleteMemberFromChat", chatID, userID).Return(nil).Once()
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
			userID := uuid.New()

			tc.setup(memberRepo, chatRepo, chatID, userID)

			err := service.LeaveFromChat(chatID, userID)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
			}

			memberRepo.AssertExpectations(t)
			chatRepo.AssertExpectations(t)
		})
	}
}

func TestIsChatMember(t *testing.T) {
	testCases := []struct {
		testName string
		setup    func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, userID uuid.UUID)
		want     bool
		wantErr  error
	}{
		{
			testName: "chat not found",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, userID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(nil, ErrChatNotFound).Once()
			},
			want:    false,
			wantErr: ErrChatNotFound,
		},
		{
			testName: "user is not chat member",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, userID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID}, nil).Once()
				memberRepo.On("FindChatMember", chatID, userID).Return(nil, ErrChatMemberNotFound).Once()
			},
			want:    false,
			wantErr: nil,
		},
		{
			testName: "user is chat member",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, userID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID}, nil).Once()
				memberRepo.On("FindChatMember", chatID, userID).Return(&ChatMember{ChatID: chatID, UserID: userID}, nil).Once()
			},
			want:    true,
			wantErr: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			memberRepo := &mockMemberRepo{}
			chatRepo := &mockChatRepo{}
			service := NewMemberService(memberRepo, chatRepo)

			chatID := uuid.New()
			userID := uuid.New()

			tc.setup(memberRepo, chatRepo, chatID, userID)

			isMember, err := service.IsChatMember(chatID, userID)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
			}

			assert.Equal(t, tc.want, isMember)

			memberRepo.AssertExpectations(t)
			chatRepo.AssertExpectations(t)
		})
	}
}

func TestPromoteToAdmin(t *testing.T) {
	testCases := []struct {
		testName string
		setup    func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, memberID uuid.UUID, requesterID uuid.UUID)
		wantErr  error
	}{
		{
			testName: "requester is not admin",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, memberID uuid.UUID, requesterID uuid.UUID) {
				memberRepo.On("FindChatMember", chatID, requesterID).Return(&ChatMember{ChatID: chatID, UserID: requesterID, Role: ChatMemberRole}, nil).Once()
			},
			wantErr: ErrNotAdmin,
		},
		{
			testName: "chat is not a group chat",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, memberID uuid.UUID, requesterID uuid.UUID) {
				memberRepo.On("FindChatMember", chatID, requesterID).Return(&ChatMember{ChatID: chatID, UserID: requesterID, Role: ChatAdminRole}, nil).Once()
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatDirect}, nil).Once()
			},
			wantErr: ErrPromoteMemberOnlyGroupChat,
		},
		{
			testName: "member is already admin",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, memberID uuid.UUID, requesterID uuid.UUID) {
				memberRepo.On("FindChatMember", chatID, requesterID).Return(&ChatMember{ChatID: chatID, UserID: requesterID, Role: ChatAdminRole}, nil).Once()
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatGroup}, nil).Once()
				memberRepo.On("FindChatMember", chatID, memberID).Return(&ChatMember{ChatID: chatID, UserID: memberID, Role: ChatAdminRole}, nil).Once()
			},
			wantErr: ErrMemberAlreadyAdmin,
		},
		{
			testName: "success",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, chatID uuid.UUID, memberID uuid.UUID, requesterID uuid.UUID) {
				memberRepo.On("FindChatMember", chatID, requesterID).Return(&ChatMember{ChatID: chatID, UserID: requesterID, Role: ChatAdminRole}, nil).Once()
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatGroup}, nil).Once()
				memberRepo.On("FindChatMember", chatID, memberID).Return(&ChatMember{ChatID: chatID, UserID: memberID, Role: ChatMemberRole}, nil).Once()
				memberRepo.On("Update", mock.MatchedBy(func(m *ChatMember) bool {
					return m.ChatID == chatID && m.UserID == memberID && m.Role == ChatAdminRole
				})).Return(nil).Once()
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
			memberID := uuid.New()
			requesterID := uuid.New()

			tc.setup(memberRepo, chatRepo, chatID, memberID, requesterID)

			member, err := service.PromoteToAdmin(chatID, memberID, requesterID)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
				assert.Nil(t, member)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, member)
				assert.Equal(t, ChatAdminRole, member.Role)
			}

			memberRepo.AssertExpectations(t)
			chatRepo.AssertExpectations(t)
		})
	}
}
