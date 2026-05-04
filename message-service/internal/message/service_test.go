package message

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockMessageRepo struct {
	mock.Mock
}

func (m *mockMessageRepo) Ping() error {
	args := m.Called()
	return args.Error(0)
}

func (m *mockMessageRepo) Create(msg *Message) (*Message, error) {
	args := m.Called(msg)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Message), args.Error(1)
}

func (m *mockMessageRepo) Update(msg *Message) (*Message, error) {
	args := m.Called(msg)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Message), args.Error(1)
}

func (m *mockMessageRepo) GetByChatID(chatID uuid.UUID, createdAt time.Time, limit int) ([]*Message, error) {
	args := m.Called(chatID, createdAt)
	return args.Get(0).([]*Message), args.Error(1)
}

func (m *mockMessageRepo) FindByID(id uuid.UUID) (*Message, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Message), args.Error(1)
}

func (m *mockMessageRepo) Delete(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *mockMessageRepo) Search(search *Search, createdAt time.Time) ([]*Message, error) {
	args := m.Called(search, createdAt)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]*Message), args.Error(1)
}

func (m *mockMessageRepo) Read(chatID, userID uuid.UUID) error {
	args := m.Called(chatID, userID)
	return args.Error(0)
}

func TestMessageService_Search(t *testing.T) {
	errBoom := errors.New("boom")
	validCreatedAt := "2026-04-30T17:00:00Z"
	parsedCreatedAt, err := time.Parse(time.RFC3339Nano, validCreatedAt)
	assert.NoError(t, err)

	testCases := []struct {
		testName            string
		query               string
		createdAt           string
		setup               func(repo *mockMessageRepo, userID uuid.UUID)
		wantErr             error
		expectSearchNotCall bool
	}{
		{
			testName:  "success search",
			query:     "test",
			createdAt: "",
			setup: func(repo *mockMessageRepo, userID uuid.UUID) {
				repo.On("Search",
					mock.MatchedBy(func(s *Search) bool {
						return s.UserID == userID && s.Query == "test"
					}),
					time.Time{},
				).Return([]*Message{
					{
						ID:   uuid.New(),
						Text: "test message",
						User: &User{},
						Chat: &Chat{},
					},
				}, nil).Once()
			},
		},
		{
			testName:  "valid createdAt is parsed and passed to repository",
			query:     "HeLLo",
			createdAt: validCreatedAt,
			setup: func(repo *mockMessageRepo, userID uuid.UUID) {
				repo.On("Search",
					mock.MatchedBy(func(s *Search) bool {
						return s.UserID == userID && s.Query == "HeLLo"
					}),
					parsedCreatedAt,
				).Return([]*Message{}, nil).Once()
			},
		},
		{
			testName:  "repository error",
			query:     "fail",
			createdAt: "",
			setup: func(repo *mockMessageRepo, userID uuid.UUID) {
				repo.On("Search",
					mock.MatchedBy(func(s *Search) bool {
						return s.UserID == userID && s.Query == "fail"
					}),
					time.Time{},
				).Return(nil, errBoom).Once()
			},
			wantErr: errBoom,
		},
		{
			testName:            "empty query returns error",
			query:               "",
			createdAt:           "",
			setup:               func(repo *mockMessageRepo, userID uuid.UUID) {},
			wantErr:             ErrSearchQueryRequired,
			expectSearchNotCall: true,
		},
		{
			testName:            "invalid createdAt returns error",
			query:               "hello",
			createdAt:           "invalid-date",
			setup:               func(repo *mockMessageRepo, userID uuid.UUID) {},
			wantErr:             ErrInvalidCreatedAtFormat,
			expectSearchNotCall: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			repo := &mockMessageRepo{}

			service := &Service{
				repo: repo,
			}

			userID := uuid.New()

			tc.setup(repo, userID)

			res, err := service.Search(&SearchMessageInput{
				UserID: userID,
				Query:  tc.query,
			}, tc.createdAt)

			if tc.wantErr != nil {
				assert.Error(t, err)
				assert.ErrorIs(t, err, tc.wantErr)
				assert.Nil(t, res)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, res)
			}

			if tc.expectSearchNotCall {
				repo.AssertNotCalled(t, "Search", mock.Anything, mock.Anything)
			}

			repo.AssertExpectations(t)
		})
	}
}
