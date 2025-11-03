package handler

import (
	"graded-challenge-p2w3/internal/domain"
	"graded-challenge-p2w3/internal/dto/request"
	dto "graded-challenge-p2w3/internal/dto/response"
	"graded-challenge-p2w3/internal/service"
	jsonres "graded-challenge-p2w3/pkg/response"
	"graded-challenge-p2w3/pkg/validator"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type WorkoutHandler struct {
	workoutService service.WorkoutService
}

func NewWorkoutHandler(workoutService service.WorkoutService) *WorkoutHandler {
	return &WorkoutHandler{
		workoutService: workoutService,
	}
}

// CreateWorkout godoc
//
//	@Summary		Create a workout
//	@Description	Create a new workout
//	@Tags			workouts
//	@Accept			json
//	@Produce		json
//	@Param			request	body		request.CreateWorkoutRequest	true	"Workout details"
//	@Success		200		{object}	response.SuccessResponse{data=response.WorkoutResponse}
//	@Failure		400		{object}	response.ErrorResponse
//	@Security		BearerAuth
//	@Router			/workouts [post]
func (h *WorkoutHandler) CreateWorkout(c echo.Context) error {
	var req request.CreateWorkoutRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, jsonres.Error(
			"BAD_REQUEST", "Invalid request body", err.Error(),
		))
	}

	if errs := validator.Validate(&req); len(errs) > 0 {
		return c.JSON(http.StatusBadRequest, jsonres.Error(
			"VALIDATION_ERROR", "Validation failed", errs,
		))
	}

	userIDStr, ok := c.Get("userID").(string)
	if !ok || userIDStr == "" {
		return c.JSON(http.StatusUnauthorized, jsonres.Error(
			"UNAUTHORIZED", "User ID not found in token", nil,
		))
	}

	parseUserId, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, jsonres.Error(
			"BAD_REQUEST", "Invalid user ID from token", err.Error(),
		))
	}

	workout := &domain.Workout{
		UserID:      uint(parseUserId),
		Name:        req.Name,
		Description: req.Description,
	}

	if err := h.workoutService.CreateWorkout(workout); err != nil {
		return c.JSON(http.StatusInternalServerError, jsonres.Error(
			"CREATE_FAILED", err.Error(), nil,
		))
	}

	return c.JSON(http.StatusCreated, jsonres.Success(
		"Workout created successfully", dto.ToWorkoutResponse(workout),
	))
}

// UpdateWorkout godoc
//
//	@Summary		Update a workout
//	@Description	Update workout details
//	@Tags			workouts
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string							true	"Workout ID"
//	@Param			request	body		request.UpdateWorkoutRequest	true	"Workout details"
//	@Success		200		{object}	response.SuccessResponse{data=response.WorkoutResponse}
//	@Failure		400		{object}	response.ErrorResponse
//	@Security		BearerAuth
//	@Router			/workouts/{id} [put]
func (h *WorkoutHandler) UpdateWorkout(c echo.Context) error {
	workoutID := c.Param("id")

	userIDStr, ok := c.Get("userID").(string)
	if !ok || userIDStr == "" {
		return c.JSON(http.StatusUnauthorized, jsonres.Error(
			"UNAUTHORIZED", "User ID not found in token", nil,
		))
	}

	parseUserId, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, jsonres.Error(
			"BAD_REQUEST", "Invalid user ID from token", err.Error(),
		))
	}

	var req request.UpdateWorkoutRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, jsonres.Error(
			"BAD_REQUEST", "Invalid request body", err.Error(),
		))
	}

	if errs := validator.Validate(&req); len(errs) > 0 {
		return c.JSON(http.StatusBadRequest, jsonres.Error(
			"VALIDATION_ERROR", "Validation error", errs,
		))
	}

	workout, err := h.workoutService.FindById(workoutID)
	if err != nil {
		return c.JSON(http.StatusNotFound, jsonres.Error(
			"NOT_FOUND", "Workout not found", nil,
		))
	}

	if workout.UserID != uint(parseUserId) {
		return c.JSON(http.StatusForbidden, jsonres.Error(
			"FORBIDDEN", "You are not authorized to update this workout", nil,
		))
	}

	workout.Name = req.Name
	workout.Description = req.Description

	if err := h.workoutService.UpdateWorkout(workout); err != nil {
		return c.JSON(http.StatusInternalServerError, jsonres.Error(
			"UPDATE_FAILED", "Failed to update workout", err.Error(),
		))
	}

	return c.JSON(http.StatusOK, jsonres.Success(
		"Workout updated successfully", dto.ToWorkoutResponse(workout),
	))
}

// FindAllWorkoutByUser godoc
//
//	@Summary		List all workouts by User
//	@Description	Get a list of all workout by user
//	@Tags			workouts
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	response.SuccessResponse{data=[]response.WorkoutResponse}
//	@Failure		500	{object}	response.ErrorResponse
//	@Router			/workouts [get]
func (h *WorkoutHandler) FindAllWorkoutByUser(c echo.Context) error {
	userId := c.QueryParam("userId")
	if userId == "" {
		userId = c.Get("userId").(string)
	}

	workouts, err := h.workoutService.FindAllWorkoutByUser(userId)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, jsonres.Error(
			"FETCH_FAILED", "Failed to fetch workouts", err.Error(),
		))
	}

	workoutResponse := make([]dto.WorkoutResponse, len(workouts))
	for i, workout := range workouts {
		workoutResponse[i] = dto.ToWorkoutResponse(&workout)
	}

	return c.JSON(http.StatusOK, jsonres.Success(
		"Workouts retrieved successfully", workoutResponse,
	))
}

// FindById godoc
//
//	@Summary		Get workout by ID
//	@Description	Get detailed information about a specific workout
//	@Tags			workouts
//	@Accept			json
//	@Produce		json
//	@Param			id	path		string	true	"workout ID"
//	@Success		200	{object}	response.SuccessResponse{data=response.WorkoutResponse}
//	@Failure		404	{object}	response.ErrorResponse
//	@Router			/workouts/{id} [get]
func (h *WorkoutHandler) FindById(c echo.Context) error {
	workoutId := c.Param("id")

	workout, err := h.workoutService.FindById(workoutId)
	if err != nil {
		return c.JSON(http.StatusNotFound, jsonres.Error(
			"NOT_FOUND", "Workout not found", nil,
		))
	}

	return c.JSON(http.StatusOK, jsonres.Success(
		"Workout by Id retrieved successfully", dto.ToWorkoutResponse(workout),
	))
}

// DeleteWorkout godoc
//
//	@Summary		Delete a workout
//	@Description	Delete a workout
//	@Tags			workouts
//	@Accept			json
//	@Produce		json
//	@Param			id	path		string	true	"Workout ID"
//	@Success		200	{object}	response.SuccessResponse
//	@Failure		500	{object}	response.ErrorResponse
//	@Security		BearerAuth
//	@Router			/workouts/{id} [delete]
func (h *WorkoutHandler) DeleteWorkout(c echo.Context) error {
	workoutId := c.Param("id")

	userIDStr, ok := c.Get("userID").(string)
	if !ok || userIDStr == "" {
		return c.JSON(http.StatusUnauthorized, jsonres.Error(
			"UNAUTHORIZED", "User ID not found in token", nil,
		))
	}

	parseUserId, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, jsonres.Error(
			"BAD_REQUEST", "Invalid user ID from token", err.Error(),
		))
	}

	workout, err := h.workoutService.FindById(workoutId)
	if err != nil {
		return c.JSON(http.StatusNotFound, jsonres.Error(
			"NOT_FOUND", "Workout not found", nil,
		))
	}

	if workout.UserID != uint(parseUserId) {
		return c.JSON(http.StatusForbidden, jsonres.Error(
			"FORBIDDEN", "You are not authorized to delete this workout", nil,
		))
	}

	if err := h.workoutService.DeleteWorkout(workoutId); err != nil {
		return c.JSON(http.StatusInternalServerError, jsonres.Error(
			"DELETE_FAILED", "Failed to delete workout", err.Error(),
		))
	}

	return c.JSON(http.StatusOK, jsonres.Success(
		"Workout deleted successfully", nil,
	))
}
