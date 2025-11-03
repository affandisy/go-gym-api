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

type ExerciseHandler struct {
	exerciseService service.ExerciseService
}

func NewExerciseHandler(exerciseService service.ExerciseService) *ExerciseHandler {
	return &ExerciseHandler{
		exerciseService: exerciseService,
	}
}

// CreateExercise godoc
//
//	@Summary		Create a Exercise
//	@Description	Create a new exercise
//	@Tags			exercises
//	@Accept			json
//	@Produce		json
//	@Param			request	body		request.CreateExerciseRequest	true	"Exercise details"
//	@Success		200		{object}	response.SuccessResponse{data=response.ExerciseResponse}
//	@Failure		400		{object}	response.ErrorResponse
//	@Security		BearerAuth
//	@Router			/exercises [post]
func (h *ExerciseHandler) CreateExercise(c echo.Context) error {
	var req request.CreateExerciseRequest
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

	parseWorkoutId, err := strconv.ParseUint(req.WorkoutId, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, jsonres.Error(
			"BAD_REQUEST", "User id invalid", err.Error(),
		))
	}

	exercise := &domain.Exercise{
		WorkoutID:   uint(parseWorkoutId),
		Name:        req.Name,
		Description: req.Description,
	}

	if err := h.exerciseService.CreateExercise(exercise); err != nil {
		return c.JSON(http.StatusInternalServerError, jsonres.Error(
			"CREATE_FAILED", err.Error(), nil,
		))
	}

	return c.JSON(http.StatusCreated, jsonres.Success(
		"Exercise created successfully", dto.ToExerciseResponse(exercise),
	))
}

// DeleteExercise godoc
//
//	@Summary		Delete a exercise
//	@Description	Delete a exercise by ID
//	@Tags			exercises
//	@Accept			json
//	@Produce		json
//	@Param			id	path		string	true	"Exercise ID"
//	@Success		200	{object}	response.SuccessResponse
//	@Failure		500	{object}	response.ErrorResponse
//	@Security		BearerAuth
//	@Router			/exercises/{id} [delete]
func (h *ExerciseHandler) DeleteExercise(c echo.Context) error {
	exerciseId := c.Param("id")

	if err := h.exerciseService.DeleteExercise(exerciseId); err != nil {
		if err.Error() == "exercise not found" {
			return c.JSON(http.StatusNotFound, jsonres.Error(
				"NOT_FOUND", err.Error(), nil,
			))
		}
		return c.JSON(http.StatusInternalServerError, jsonres.Error(
			"DELETE_FAILED", "Failed to delete exercise", err.Error(),
		))
	}

	return c.JSON(http.StatusOK, jsonres.Success(
		"Exercise deleted successfully", nil,
	))
}
