package rest

import (
	"context"
	"errors"
	"event-booker/internal/response"
	"event-booker/internal/types/domain"
	"event-booker/internal/types/dto"
	"fmt"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
	"net/http"
)

type User interface {
	Register(ctx context.Context, user dto.RegisterUser) (string, error)
	Login(ctx context.Context, creds dto.LoginUser) (string, error)
}

type Validator interface {
	Validate(i interface{}) error
}

type UserHandler struct {
	user      User
	validator Validator
}

func NewUserHandler(user User, validator Validator) *UserHandler {
	return &UserHandler{user: user, validator: validator}
}

func (h *UserHandler) SignUp(c *ginext.Context) {
	var user dto.RegisterUser
	if err := c.BindJSON(&user); err != nil {
		response.Error("invalid request body").WriteJSON(c, http.StatusBadRequest)
		return
	}

	if err := h.validator.Validate(user); err != nil {
		response.Error(fmt.Sprintf("validation error: %s", err.Error())).WriteJSON(c, http.StatusBadRequest)
		return
	}

	ID, err := h.user.Register(c.Request.Context(), user)
	if err != nil {
		if errors.Is(err, domain.ErrUserAlreadyExists) {
			response.Error("user with such email already exists").WriteJSON(c, http.StatusConflict)
			return
		}
		zlog.Logger.Error().Err(err).Str("email", user.Email).Msg("failed to register user")
		response.Error("internal server error, try again later").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Raw(c, http.StatusCreated, ginext.H{"user_id": ID})
}

func (h *UserHandler) SignIn(c *ginext.Context) {
	var user dto.LoginUser
	if err := c.BindJSON(&user); err != nil {
		response.Error("invalid request body").WriteJSON(c, http.StatusBadRequest)
		return
	}

	if err := h.validator.Validate(user); err != nil {
		response.Error(fmt.Sprintf("validation error: %s", err.Error())).WriteJSON(c, http.StatusBadRequest)
		return
	}

	token, err := h.user.Login(c.Request.Context(), user)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			response.Error("invalid email or password").WriteJSON(c, http.StatusUnauthorized)
			return
		}
		zlog.Logger.Error().Err(err).Str("email", user.Email).Msg("failed to login user")
		response.Error("internal server error, try again later").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Raw(c, http.StatusOK, ginext.H{"token": token})
}
