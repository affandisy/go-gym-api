package handler

import (
	dto "graded-challenge-p2w3/internal/dto/response"
	"graded-challenge-p2w3/internal/service"
	jsonres "graded-challenge-p2w3/pkg/response"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// GetUserById godoc
//
//	@Summary		Get User by ID
//	@Description	Get detailed information about a specific user
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			id	path		string	true	"user ID"
//	@Success		200	{object}	response.SuccessResponse{data=response.UserResponse}
//	@Failure		404	{object}	response.ErrorResponse
//	@Router			/users/{id} [get]
func (h *UserHandler) GetUserById(c echo.Context) error {
	userId := c.Param("id")

	user, err := h.userService.FindUserById(userId)
	if err != nil {
		return c.JSON(http.StatusNotFound, jsonres.Error(
			"NOT_FOUND", "User not found", nil,
		))
	}

	return c.JSON(http.StatusOK, dto.ToUserResponse(user))
}

// GetBMI godoc
//
//	@Summary		Get BMI
//	@Description	Get detailed information about a specific user BMI
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			id	path		string	true	"user ID"
//	@Success		200	{object}	response.SuccessResponse{data=response.BMIResponse}
//	@Failure		404	{object}	response.ErrorResponse
//	@Router			/users/bmi [get]
func (h *UserHandler) GetBMI(c echo.Context) error {

	userIDStr, ok := c.Get("userID").(string)
	if !ok || userIDStr == "" {
		return c.JSON(http.StatusUnauthorized, jsonres.Error(
			"UNAUTHORIZED", "User ID not found in token", nil,
		))
	}

	userIDInt, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, jsonres.Error(
			"BAD_REQUEST", "Invalid user ID", nil,
		))
	}

	bmiResponse, err := h.userService.GetBMI(uint(userIDInt))
	if err != nil {
		if err.Error() == "user not found" {
			return c.JSON(http.StatusNotFound, jsonres.Error(
				"NOT_FOUND", err.Error(), nil,
			))
		}
		if err.Error() == "weight and height must be greater than 0" {
			return c.JSON(http.StatusBadRequest, jsonres.Error(
				"VALIDATION_ERROR", err.Error(), nil,
			))
		}
		return c.JSON(http.StatusInternalServerError, jsonres.Error(
			"INTERNAL_SERVER_ERROR", "Failed to calculate BMI", err.Error(),
		))
	}

	return c.JSON(http.StatusOK, dto.ToBMIResponse(bmiResponse))
}
