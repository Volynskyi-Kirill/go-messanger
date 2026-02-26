package user

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByID(id uuid.UUID) (*User, error) {
	var u User
	err := r.db.First(&u, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *Repository) Create(u *User) (*User, error) {
	err := r.db.Create(u).Error
	return u, err
}

func (r *Repository) FindByEmail(email string) (*User, error) {
	var u User
	err := r.db.Where("email = ?", email).First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *Repository) SearchByName(name string) ([]*User, error) {
	var users []*User
	err := r.db.
		Where("name ILIKE ?", "%"+name+"%").
		Limit(10).
		Find(&users).Error
	return users, err
}

func (r *Repository) SearchByEmail(email string) ([]*User, error) {
	var users []*User
	err := r.db.
		Where("email ILIKE ?", "%"+email+"%").
		Limit(10).
		Find(&users).Error
	return users, err
}

func (r *Repository) Update(u *User) error {
	return r.db.Save(u).Error
}
