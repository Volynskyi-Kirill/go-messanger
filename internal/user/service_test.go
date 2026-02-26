package user

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockUserRepo struct {
	mock.Mock
}

func (m *mockUserRepo) SearchByName(name string) ([]*User, error) {
	args := m.Called(name)
	var users []*User
	if args.Get(0) != nil {
		users = args.Get(0).([]*User)
	}

	return users, args.Error(1)
}

func (m *mockUserRepo) FindByID(id uuid.UUID) (*User, error)        { return nil, nil }
func (m *mockUserRepo) Create(u *User) (*User, error)               { return nil, nil }
func (m *mockUserRepo) FindByEmail(email string) (*User, error)     { return nil, nil }
func (m *mockUserRepo) SearchByEmail(email string) ([]*User, error) { return nil, nil }
func (m *mockUserRepo) Update(u *User) error                        { return nil }

func TestSearchByName(t *testing.T) {
	asserts := assert.New(t)
	mockRepo := &mockUserRepo{}
	service := NewService(mockRepo)

	testCases := []struct {
		testName   string
		inputName  string
		mockReturn []*User
		wantErr    bool
	}{
		{
			testName:  "Too short name",
			inputName: "A",
			wantErr:   true,
		},
		{
			testName:  "Too long name",
			inputName: strings.Repeat("long", 1000),
			wantErr:   true,
		},
		{
			testName:   "Valid name",
			inputName:  "Max",
			mockReturn: []*User{{Name: "Max"}},
			wantErr:    false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			if !tc.wantErr {
				mockRepo.On("SearchByName", tc.inputName).Return(tc.mockReturn, nil).Once()
			}

			users, err := service.SearchByName(tc.inputName)
			if tc.wantErr {
				asserts.Error(err)
				asserts.Nil(users)
				return
			}
			asserts.NoError(err)
			asserts.Equal(tc.mockReturn, users)
			mockRepo.AssertExpectations(t)
		})
	}

}
