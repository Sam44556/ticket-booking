package auth

import (
	"errors"
	"log"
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
	refresh    *auth.RefreshTokenUseCase
	getProfile *auth.GetProfileUseCase
}

func NewHandler(
	register *auth.RegisterUseCase,
	login *auth.LoginUseCase,
	refresh *auth.RefreshTokenUseCase,
	getProfile *auth.GetProfileUseCase,
) *Handler {
	return &Handler{
		register:   register,
		login:      login,
		refresh:    refresh,
		getProfile: getProfile,
	}
}

// Register godoc
// @Summary      Register a new user
// @Description  Creates a new attendee account in the system
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request body authdto.RegisterRequest true "Registration details"
// @Success      201 {object} response.SuccessResponse{data=authdto.RegisterResponse} "User registered successfully"
// @Failure      400 {object} response.ErrorResponse "Invalid request data or validation error"
// @Failure      409 {object} response.ErrorResponse "Email already registered"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /auth/register [post]
func toUserResponse(u *user.User) authdto.UserResponse {
	return authdto.UserResponse{
		ID:       u.ID,
		FullName: u.FullName,
		Email:    u.Email,
		Phone:    u.Phone,
		Role:     string(u.Role),
		IsActive: u.IsActive,
	}
}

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
		Role:     req.Role,
	}

	newUser, err := h.register.Execute(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, user.ErrUserAlreadyExists) {
			response.Fail(c, http.StatusConflict, "USER_EXISTS", "Email or phone number is already registered")
			return
		}
		log.Printf("auth.Register error: %v", err)
		response.InternalServerError(c)
		return
	}

	res := authdto.RegisterResponse{
		ID:        newUser.ID,
		FullName:  newUser.FullName,
		Email:     newUser.Email,
		Phone:     newUser.Phone,
		Role:      string(newUser.Role),
		IsActive:  newUser.IsActive,
		CreatedAt: newUser.CreatedAt,
	}

	response.Created(c, "User registered successfully", res)
}

// Login godoc
// @Summary      User login
// @Description  Authenticates a user and returns a JWT access token
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request body authdto.LoginRequest true "Login credentials"
// @Success      200 {object} response.SuccessResponse{data=authdto.LoginResponse} "Login successful"
// @Failure      400 {object} response.ErrorResponse "Invalid request data"
// @Failure      401 {object} response.ErrorResponse "Invalid email or password"
// @Failure      403 {object} response.ErrorResponse "Account is inactive"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /auth/login [post]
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
		User:        toUserResponse(output.User),
	}

	response.OK(c, "Login successful", res)
}

func (h *Handler) RefreshToken(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	output, err := h.refresh.Execute(c.Request.Context(), userID)
	if err != nil {
		if err == user.ErrUserInactive {
			response.Fail(c, http.StatusForbidden, "USER_INACTIVE", "Account is inactive")
			return
		}
		if err == user.ErrUserNotFound {
			response.NotFound(c, "User not found")
			return
		}
		response.InternalServerError(c)
		return
	}

	response.OK(c, "Session refreshed", authdto.LoginResponse{
		AccessToken: output.Token,
		TokenType:   "Bearer",
		User:        toUserResponse(output.User),
	})
}

// GetProfile godoc
// @Summary      Get current user profile
// @Description  Returns the authenticated user's profile information
// @Tags         Authentication
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.SuccessResponse{data=authdto.UserResponse} "Profile retrieved successfully"
// @Failure      401 {object} response.ErrorResponse "Authentication required or invalid token"
// @Failure      404 {object} response.ErrorResponse "User not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /auth/profile [get]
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

	response.OK(c, "Profile retrieved successfully", toUserResponse(currentUser))
}
