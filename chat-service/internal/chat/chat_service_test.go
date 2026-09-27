package chat

import (
	"context"
	"errors"
	"messenger/shared/rabbitmq/events"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockEventProducer struct {
	mock.Mock
}

func (m *mockEventProducer) Publish(ctx context.Context, routingKey string, event any) error {
	args := m.Called(ctx, routingKey, event)
	return args.Error(0)
}

func TestChatService_Read(t *testing.T) {
	errBoom := errors.New("boom")

	testCases := []struct {
		testName                 string
		setup                    func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, producer *mockEventProducer, chatID, userID uuid.UUID)
		wantErr                  error
		expectResetUnreadNotCall bool
	}{
		{
			testName: "reset unread count error",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, producer *mockEventProducer, chatID, userID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatGroup}, nil).Once()
				memberRepo.On("ResetUnreadCount", chatID, userID).Return(errBoom).Once()
			},
			wantErr: errBoom,
		},
		{
			testName: "chat repo FindByID error",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, producer *mockEventProducer, chatID, userID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(nil, errBoom).Once()
			},
			wantErr:                  errBoom,
			expectResetUnreadNotCall: true,
		},
		{
			testName: "direct chat - find chat members error",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, producer *mockEventProducer, chatID, userID uuid.UUID) {
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatDirect}, nil).Once()
				memberRepo.On("FindChatMembers", chatID).Return(nil, errBoom).Once()
			},
			wantErr:                  errBoom,
			expectResetUnreadNotCall: true,
		},
		{
			testName: "direct chat - publish read event error",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, producer *mockEventProducer, chatID, userID uuid.UUID) {
				senderID := uuid.New()

				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatDirect}, nil).Once()
				memberRepo.On("FindChatMembers", chatID).Return([]*ChatMember{{UserID: userID}, {UserID: senderID}}, nil).Once()
				producer.On("Publish", mock.Anything, events.MessageReadRoutingKey, mock.Anything).Return(errBoom).Once()
			},
			wantErr:                  errBoom,
			expectResetUnreadNotCall: true,
		},
		{
			testName: "direct chat - success",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, producer *mockEventProducer, chatID, userID uuid.UUID) {
				senderID := uuid.New()

				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatDirect}, nil).Once()
				memberRepo.On("FindChatMembers", chatID).Return([]*ChatMember{{UserID: userID}, {UserID: senderID}}, nil).Once()
				producer.On("Publish", mock.Anything, events.MessageReadRoutingKey, mock.Anything).Return(nil).Once()
				memberRepo.On("ResetUnreadCount", chatID, userID).Return(nil).Once()
			},
			wantErr: nil,
		},
		{
			testName: "group chat - message repo Read is not called",
			setup: func(memberRepo *mockMemberRepo, chatRepo *mockChatRepo, producer *mockEventProducer, chatID, userID uuid.UUID) {
				memberRepo.On("ResetUnreadCount", chatID, userID).Return(nil).Once()
				chatRepo.On("FindByID", chatID).Return(&Chat{ID: chatID, Type: ChatGroup}, nil).Once()
			},
			wantErr: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			memberRepo := &mockMemberRepo{}
			chatRepo := &mockChatRepo{}
			producer := &mockEventProducer{}
			service := NewService(chatRepo, memberRepo, producer, MemberService{})

			chatID := uuid.New()
			userID := uuid.New()

			tc.setup(memberRepo, chatRepo, producer, chatID, userID)

			err := service.Read(context.Background(), chatID, userID)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
			}

			if tc.expectResetUnreadNotCall {
				memberRepo.AssertNotCalled(t, "ResetUnreadCount", chatID, userID)
			}

			memberRepo.AssertExpectations(t)
			chatRepo.AssertExpectations(t)
			producer.AssertExpectations(t)
		})
	}
}

func TestChatService_HealthStatus(t *testing.T) {
	testCases := []struct {
		testName string
		pingErr  error
		want     string
	}{
		{
			testName: "repo healthy",
			want:     "ok",
		},
		{
			testName: "repo unavailable",
			pingErr:  errors.New("boom"),
			want:     "error",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			chatRepo := &mockChatRepo{}
			if tc.pingErr != nil {
				chatRepo.On("Ping").Return(tc.pingErr).Once()
			} else {
				chatRepo.On("Ping").Return(nil).Once()
			}

			service := NewService(chatRepo, &mockMemberRepo{}, &mockEventProducer{}, MemberService{})

			assert.Equal(t, tc.want, service.HealthStatus())
			chatRepo.AssertExpectations(t)
		})
	}
}
