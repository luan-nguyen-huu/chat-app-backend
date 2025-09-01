package domain

import (
	"github.com/jackc/pgx/v5/pgtype"
)

type User struct {
	ID        pgtype.UUID
	Username  string
	Password  string
	Bio       pgtype.Text
	CreatedAt pgtype.Timestamptz
	DeletedAt pgtype.Timestamptz
	UpdatedAt pgtype.Timestamptz
}

type UserRepositoryInterface interface {
	CreateUser(user *User) error
}