package handler

import (
	"encoding/json"
	"net/http"

	dto "github.com/luan-nguyen-huu/chat-app-backend/internal/handler/dto/auth"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/middlewares"
	"github.com/luan-nguyen-huu/chat-app-backend/internal/usecase"
	utils "github.com/luan-nguyen-huu/chat-app-backend/internal/utils"
	response "github.com/luan-nguyen-huu/chat-app-backend/internal/utils/response"
)


type UserHandler struct {
	usecase usecase.UserUsecaseInterface
}

func NewUserHandler(usecase usecase.UserUsecaseInterface) *UserHandler {
	return &UserHandler{usecase: usecase}
}


func (u *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.ErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if err := req.Validate(); err != nil {
		response.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := u.usecase.RegisterUser(req.Username, req.Password, req.Bio); err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "Failed to register user")
		return
	}

	response.SuccessResponse(w, http.StatusCreated, "User registered successfully", nil)
}

func (u *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.ErrorResponse(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if err := req.Validate(); err != nil {
		response.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	accessToken, refreshToken, err := u.usecase.LoginUser(req.Username, req.Password)
	if err != nil {
		response.ErrorResponse(w, http.StatusUnauthorized, "Invalid username or password")
		return
	}

	utils.SetCookiesForRefreshToken(w, refreshToken)

	response.SuccessResponse(w, http.StatusOK, "Login successful", dto.LoginResponse{
		AccessToken:  accessToken,
	})
}

func (u *UserHandler) GetMyProfile(w http.ResponseWriter, r *http.Request) {
	claims, ok := middlewares.GetUserClaims(r.Context())
	if !ok {
		response.ErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	user, err := u.usecase.GetMyProfile(claims.UserID.String())
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve user profile")
		return
	}
	proflile := dto.UserProfileResponse{
		Username: user.Username,
		Bio:      user.Bio,
	}
	response.SuccessResponse(w, http.StatusOK, "User profile retrieved successfully", proflile)
}

func (u *UserHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		response.ErrorResponse(w, http.StatusUnauthorized, "Refresh token not provided")
		return
	}

	newAccessToken, newRefreshToken, err := u.usecase.Refresh(cookie.Value)
	if err != nil {
		response.ErrorResponse(w, http.StatusUnauthorized, err.Error())
		return
	}

	utils.SetCookiesForRefreshToken(w, newRefreshToken)

	response.SuccessResponse(w, http.StatusOK, "Token refreshed successfully", dto.LoginResponse{
		AccessToken: newAccessToken,
	})
}