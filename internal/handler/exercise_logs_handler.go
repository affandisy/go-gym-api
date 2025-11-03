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

type ExerciseLogsHandler struct {
	exerciseLogsService service.ExerciseLogsService
}

func NewExerciseLogsHandler(exlogService service.ExerciseLogsService) *ExerciseLogsHandler {
	return &ExerciseLogsHandler{
		exerciseLogsService: exlogService,
	}
}

// CreateExerciseLogs godoc
//
//	@Summary		Create a Exercise Logs
//	@Description	Create a new exercise Logs
//	@Tags			logs
//	@Accept			json
//	@Produce		json
//	@Param			request	body		request.CreateExerciseLogsRequest	true	"Exercise logs details"
//	@Success		200		{object}	response.SuccessResponse{data=response.ExerciseLogsResponse}
//	@Failure		400		{object}	response.ErrorResponse
//	@Security		BearerAuth
//	@Router			/logs [post]
func (h *ExerciseLogsHandler) CreateExerciseLogs(c echo.Context) error {
	var req request.CreateExerciseLogsRequest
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

	parseExerciseId, err := strconv.ParseUint(req.ExerciseId, 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, jsonres.Error(
			"BAD_REQUEST", "Exercise id invalid", err.Error(),
		))
	}

	exerciseLogs := &domain.ExerciseLogs{
		UserID:     uint(parseUserId),
		ExerciseID: uint(parseExerciseId),
		SetCount:   req.SetCount,
		RepCount:   req.RepCount,
		Weight:     req.Weight,
	}

	if err := h.exerciseLogsService.CreateExerciseLogs(exerciseLogs); err != nil {
		return c.JSON(http.StatusInternalServerError, jsonres.Error(
			"CREATE_FAILED", err.Error(), nil,
		))
	}

	return c.JSON(http.StatusCreated, jsonres.Success(
		"Exercise logs created successfully", dto.ToExerciseLogsResponse(exerciseLogs),
	))
}

// FindAllExerciseLogsByUser godoc
//
//	@Summary		List all Exercise Logs by User
//	@Description	Get a list of all exercises logs by user
//	@Tags			logs
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	response.SuccessResponse{data=[]response.ExerciseLogsResponse}
//	@Failure		500	{object}	response.ErrorResponse
//	@Router			/logs [get]
func (h *ExerciseLogsHandler) FindAllExerciseLogsByUser(c echo.Context) error {
	userId := c.QueryParam("userId")
	if userId == "" {
		userId = c.Get("userId").(string)
	}

	exerciseLogs, err := h.exerciseLogsService.FindAllExerciseLogsByUser(userId)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, jsonres.Error(
			"FETCH_FAILED", "Failed to fetch exercise logs", err.Error(),
		))
	}

	exerciseLogsResponse := make([]dto.ExerciseLogsResponse, len(exerciseLogs))
	for i, exerciseLog := range exerciseLogs {
		exerciseLogsResponse[i] = dto.ToExerciseLogsResponse(&exerciseLog)
	}

	return c.JSON(http.StatusOK, jsonres.Success(
		"Exercise logs retrieved successfully", exerciseLogsResponse,
	))
}
