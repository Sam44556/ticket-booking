package auth

import (
	"net/http"

	"github.com/Sam44556/ticket-booking/backend/internal/application/auth"
	authdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/auth"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	"github.com/Sam44556/ticket-booking/backend/internal/domain/user"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	register   *auth.RegisterUseCase
	login      *auth.LoginUseCase
	getProfile *auth.GetProfileUseCase
}

func NewHandler(
	register *auth.RegisterUseCase,
	login *auth.LoginUseCase,
	getProfile *auth.GetProfileUseCase,
) *Handler {
	return &Handler{
		register:   register,
		login:      login,
		getProfile: getProfile,
	}
}

// Register handles POST /auth/register
func (h *Handler) Register(c *gin.Context) {
	var req authdto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := auth.RegisterInput{
		FullName: req.FullName,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: req.Password,
	}

	newUser, err := h.register.Execute(c.Request.Context(), input)
	if err != nil {
		if err == user.ErrUserAlreadyExists {
			response.Fail(c, http.StatusConflict, "Email already registered", nil)
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := authdto.UserResponse{
		ID:        newUser.ID,
		FullName:  newUser.FullName,
		Email:     newUser.Email,
		Phone:     newUser.Phone,
		Role:      string(newUser.Role),
		IsActive:  newUser.IsActive,
		CreatedAt: newUser.CreatedAt,
	}

	response.Created(c, res)
}

// Login handles POST /auth/login
func (h *Handler) Login(c *gin.Context) {
	var req authdto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := auth.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	}

	output, err := h.login.Execute(c.Request.Context(), input)
	if err != nil {
		if err == user.ErrUserNotFound || err == auth.ErrInvalidCredentials {
			response.Unauthorized(c, "Invalid email or password")
			return
		}
		if err == user.ErrUserInactive {
			response.Fail(c, http.StatusForbidden, "Account is inactive", nil)
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := authdto.LoginResponse{
		Token: output.Token,
		User: authdto.UserResponse{
			ID:        output.User.ID,
			FullName:  output.User.FullName,
			Email:     output.User.Email,
			Phone:     output.User.Phone,
			Role:      string(output.User.Role),
			IsActive:  output.User.IsActive,
			CreatedAt: output.User.CreatedAt,
		},
	}

	response.OK(c, res)
}

// GetProfile handles GET /auth/profile
func (h *Handler) GetProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	currentUser, err := h.getProfile.Execute(c.Request.Context(), userID)
	if err != nil {
		if err == user.ErrUserNotFound {
			response.NotFound(c, "User not found")
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := authdto.UserResponse{
		ID:        currentUser.ID,
		FullName:  currentUser.FullName,
		Email:     currentUser.Email,
		Phone:     currentUser.Phone,
		Role:      string(currentUser.Role),
		IsActive:  currentUser.IsActive,
		CreatedAt: currentUser.CreatedAt,
	}

	response.OK(c, res)
}
