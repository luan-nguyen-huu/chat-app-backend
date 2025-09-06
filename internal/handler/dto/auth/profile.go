package dto

import "github.com/jackc/pgx/v5/pgtype"

type UserProfileResponse struct {
	Username string      `json:"username"`
	Bio      pgtype.Text `json:"bio"`
}