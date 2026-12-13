package organizer

import (
	"net/http"

	"github.com/Sam44556/ticket-booking/backend/internal/application/organizer"
	organizerdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/organizer"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	register      *organizer.RegisterUseCase
	getMyOrganizer *organizer.GetMyOrganizerUseCase
	getOrganizer  *organizer.GetOrganizerUseCase
	update        *organizer.UpdateUseCase
	approve       *organizer.ApproveUseCase
	reject        *organizer.RejectUseCase
}

func NewHandler(
	register *organizer.RegisterUseCase,
	getMyOrganizer *organizer.GetMyOrganizerUseCase,
	getOrganizer *organizer.GetOrganizerUseCase,
	update *organizer.UpdateUseCase,
	approve *organizer.ApproveUseCase,
	reject *organizer.RejectUseCase,
) *Handler {
	return &Handler{
		register:      register,
		getMyOrganizer: getMyOrganizer,
		getOrganizer:  getOrganizer,
		update:        update,
		approve:       approve,
		reject:        reject,
	}
}

// Register godoc
// @Summary      Register as an organizer
// @Description  Allows an authenticated user to register as an event organizer
// @Tags         Organizers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body organizerdto.RegisterOrganizerRequest true "Organizer registration details"
// @Success      201 {object} response.SuccessResponse{data=organizerdto.OrganizerResponse} "Organizer registered successfully"
// @Failure      400 {object} response.ErrorResponse "Invalid request data"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      404 {object} response.ErrorResponse "User not found"
// @Failure      409 {object} response.ErrorResponse "Organizer account already exists"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /organizers/register [post]
func (h *Handler) Register(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	var req organizerdto.RegisterOrganizerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := organizer.RegisterInput{
		UserID:           userID,
		OrganizationName: req.OrganizationName,
		ContactEmail:     req.ContactEmail,
		ContactPhone:     req.ContactPhone,
		Description:      req.Description,
		Address:          req.Address,
	}

	newOrganizer, err := h.register.Execute(c.Request.Context(), input)
	if err != nil {
		if err == organizer.ErrUserNotFound {
			response.NotFound(c, "User not found")
			return
		}
		if err == organizer.ErrOrganizerAlreadyExists {
			response.Fail(c, http.StatusConflict, "ERROR", "Organizer account already exists")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := organizerdto.OrganizerResponse{
		ID:                 newOrganizer.ID,
		UserID:             newOrganizer.UserID,
		OrganizationName:   newOrganizer.OrganizationName,
		ContactEmail:       newOrganizer.ContactEmail,
		ContactPhone:       newOrganizer.ContactPhone,
		Description:        newOrganizer.Description,
		Address:            newOrganizer.Address,
		VerificationStatus: string(newOrganizer.VerificationStatus),
		CreatedAt:          newOrganizer.CreatedAt,
		UpdatedAt:          newOrganizer.UpdatedAt,
	}

	response.Created(c, "Operation successful", res)
}

// GetMyOrganizer godoc
// @Summary      Get my organizer account
// @Description  Returns the authenticated user's organizer account information
// @Tags         Organizers
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.SuccessResponse{data=organizerdto.OrganizerResponse} "Operation successful"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      404 {object} response.ErrorResponse "Organizer account not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /organizers/me [get]
func (h *Handler) GetMyOrganizer(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	org, err := h.getMyOrganizer.Execute(c.Request.Context(), userID)
	if err != nil {
		if err == organizer.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := organizerdto.OrganizerResponse{
		ID:                 org.ID,
		UserID:             org.UserID,
		OrganizationName:   org.OrganizationName,
		ContactEmail:       org.ContactEmail,
		ContactPhone:       org.ContactPhone,
		Description:        org.Description,
		Address:            org.Address,
		VerificationStatus: string(org.VerificationStatus),
		CreatedAt:          org.CreatedAt,
		UpdatedAt:          org.UpdatedAt,
	}

	response.OK(c, "Operation successful", res)
}

// GetOrganizer godoc
// @Summary      Get organizer by ID (Admin only)
// @Description  Returns organizer details by ID. Requires admin role.
// @Tags         Organizers
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Organizer ID"
// @Success      200 {object} response.SuccessResponse{data=organizerdto.OrganizerResponse} "Operation successful"
// @Failure      400 {object} response.ErrorResponse "Organizer ID required"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Admin access required"
// @Failure      404 {object} response.ErrorResponse "User or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /organizers/{id} [get]
func (h *Handler) GetOrganizer(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	organizerID := c.Param("id")
	if organizerID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Organizer ID required")
		return
	}

	org, err := h.getOrganizer.Execute(c.Request.Context(), userID, organizerID)
	if err != nil {
		if err == organizer.ErrUserNotFound {
			response.NotFound(c, "User not found")
			return
		}
		if err == organizer.ErrUnauthorized {
			response.Forbidden(c, "Admin access required")
			return
		}
		if err == organizer.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer not found")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := organizerdto.OrganizerResponse{
		ID:                 org.ID,
		UserID:             org.UserID,
		OrganizationName:   org.OrganizationName,
		ContactEmail:       org.ContactEmail,
		ContactPhone:       org.ContactPhone,
		Description:        org.Description,
		Address:            org.Address,
		VerificationStatus: string(org.VerificationStatus),
		CreatedAt:          org.CreatedAt,
		UpdatedAt:          org.UpdatedAt,
	}

	response.OK(c, "Operation successful", res)
}

// Update godoc
// @Summary      Update my organizer account
// @Description  Updates the authenticated user's organizer account information
// @Tags         Organizers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body organizerdto.UpdateOrganizerRequest true "Updated organizer details"
// @Success      200 {object} response.SuccessResponse{data=organizerdto.OrganizerResponse} "Operation successful"
// @Failure      400 {object} response.ErrorResponse "Invalid request data"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      404 {object} response.ErrorResponse "Organizer account not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /organizers/me [put]
func (h *Handler) Update(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	var req organizerdto.UpdateOrganizerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := organizer.UpdateInput{
		UserID:           userID,
		OrganizationName: req.OrganizationName,
		ContactEmail:     req.ContactEmail,
		ContactPhone:     req.ContactPhone,
		Description:      req.Description,
		Address:          req.Address,
	}

	updatedOrganizer, err := h.update.Execute(c.Request.Context(), input)
	if err != nil {
		if err == organizer.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := organizerdto.OrganizerResponse{
		ID:                 updatedOrganizer.ID,
		UserID:             updatedOrganizer.UserID,
		OrganizationName:   updatedOrganizer.OrganizationName,
		ContactEmail:       updatedOrganizer.ContactEmail,
		ContactPhone:       updatedOrganizer.ContactPhone,
		Description:        updatedOrganizer.Description,
		Address:            updatedOrganizer.Address,
		VerificationStatus: string(updatedOrganizer.VerificationStatus),
		CreatedAt:          updatedOrganizer.CreatedAt,
		UpdatedAt:          updatedOrganizer.UpdatedAt,
	}

	response.OK(c, "Operation successful", res)
}

// Approve godoc
// @Summary      Approve organizer (Admin only)
// @Description  Approves a pending organizer account. Requires admin role.
// @Tags         Organizers
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Organizer ID"
// @Success      200 {object} response.SuccessResponse{data=organizerdto.OrganizerResponse} "Operation successful"
// @Failure      400 {object} response.ErrorResponse "Organizer ID required or cannot approve in current status"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Admin access required"
// @Failure      404 {object} response.ErrorResponse "User or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /organizers/{id}/approve [post]
func (h *Handler) Approve(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	organizerID := c.Param("id")
	if organizerID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Organizer ID required")
		return
	}

	approvedOrganizer, err := h.approve.Execute(c.Request.Context(), userID, organizerID)
	if err != nil {
		if err == organizer.ErrUserNotFound {
			response.NotFound(c, "User not found")
			return
		}
		if err == organizer.ErrUnauthorized {
			response.Forbidden(c, "Admin access required")
			return
		}
		if err == organizer.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer not found")
			return
		}
		if err == organizerdomain.ErrInvalidVerificationStatus {
			response.Fail(c, http.StatusBadRequest, "ERROR", "Cannot approve organizer in current status")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := organizerdto.OrganizerResponse{
		ID:                 approvedOrganizer.ID,
		UserID:             approvedOrganizer.UserID,
		OrganizationName:   approvedOrganizer.OrganizationName,
		ContactEmail:       approvedOrganizer.ContactEmail,
		ContactPhone:       approvedOrganizer.ContactPhone,
		Description:        approvedOrganizer.Description,
		Address:            approvedOrganizer.Address,
		VerificationStatus: string(approvedOrganizer.VerificationStatus),
		CreatedAt:          approvedOrganizer.CreatedAt,
		UpdatedAt:          approvedOrganizer.UpdatedAt,
	}

	response.OK(c, "Operation successful", res)
}

// Reject godoc
// @Summary      Reject organizer (Admin only)
// @Description  Rejects a pending organizer account. Requires admin role.
// @Tags         Organizers
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Organizer ID"
// @Success      200 {object} response.SuccessResponse{data=organizerdto.OrganizerResponse} "Operation successful"
// @Failure      400 {object} response.ErrorResponse "Organizer ID required or cannot reject in current status"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Admin access required"
// @Failure      404 {object} response.ErrorResponse "User or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /organizers/{id}/reject [post]
func (h *Handler) Reject(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	organizerID := c.Param("id")
	if organizerID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Organizer ID required")
		return
	}

	rejectedOrganizer, err := h.reject.Execute(c.Request.Context(), userID, organizerID)
	if err != nil {
		if err == organizer.ErrUserNotFound {
			response.NotFound(c, "User not found")
			return
		}
		if err == organizer.ErrUnauthorized {
			response.Forbidden(c, "Admin access required")
			return
		}
		if err == organizer.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer not found")
			return
		}
		if err == organizerdomain.ErrInvalidVerificationStatus {
			response.Fail(c, http.StatusBadRequest, "ERROR", "Cannot reject organizer in current status")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := organizerdto.OrganizerResponse{
		ID:                 rejectedOrganizer.ID,
		UserID:             rejectedOrganizer.UserID,
		OrganizationName:   rejectedOrganizer.OrganizationName,
		ContactEmail:       rejectedOrganizer.ContactEmail,
		ContactPhone:       rejectedOrganizer.ContactPhone,
		Description:        rejectedOrganizer.Description,
		Address:            rejectedOrganizer.Address,
		VerificationStatus: string(rejectedOrganizer.VerificationStatus),
		CreatedAt:          rejectedOrganizer.CreatedAt,
		UpdatedAt:          rejectedOrganizer.UpdatedAt,
	}

	response.OK(c, "Operation successful", res)
}

