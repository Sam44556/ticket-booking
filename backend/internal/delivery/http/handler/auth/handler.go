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
			response.Fail(c, http.StatusConflict, "USER_EXISTS", "Email already registered")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := authdto.RegisterResponse{
		ID:        newUser.ID,
		FullName:  newUser.FullName,
		Email:     newUser.Email,
		Phone:     newUser.Phone,
		Role:      string(newUser.Role),
		CreatedAt: newUser.CreatedAt,
	}

	response.Created(c, "User registered successfully", res)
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
			response.Fail(c, http.StatusForbidden, "USER_INACTIVE", "Account is inactive")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := authdto.LoginResponse{
		AccessToken: output.Token,
		TokenType:   "Bearer",
		User: authdto.UserResponse{
			ID:        output.User.ID,
			FullName:  output.User.FullName,
			Email:     output.User.Email,
			Phone:     output.User.Phone,
			Role:      string(output.User.Role),
		},
	}

	response.OK(c, "Login successful", res)
}

// GetProfile handles GET /auth/profile
func (h *Handler) GetProfile(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	currentUser, err := h.getProfile.Execute(c.Request.Context(), userID)
	if err != nil {
		if err == user.ErrUserNotFound {
			response.NotFound(c, "User not found")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := authdto.UserResponse{
		ID:        currentUser.ID,
		FullName:  currentUser.FullName,
		Email:     currentUser.Email,
		Phone:     currentUser.Phone,
		Role:      string(currentUser.Role),
	}

	response.OK(c, "Profile retrieved successfully", res)
}
