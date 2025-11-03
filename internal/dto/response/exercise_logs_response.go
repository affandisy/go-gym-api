package response

import (
	"graded-challenge-p2w3/internal/domain"
	"time"
)

type ExerciseLogsResponse struct {
	ID         uint      `json:"id"`
	ExerciseId uint      `json:"exercise_id"`
	UserId     uint      `json:"user_id"`
	SetCount   int       `json:"set_count"`
	RepCount   int       `json:"rep_count"`
	Weight     float64   `json:"weight"`
	CreatedAt  time.Time `json:"created_at"`
}

func ToExerciseLogsResponse(exerciseLogs *domain.ExerciseLogs) ExerciseLogsResponse {
	resp := ExerciseLogsResponse{
		ID:         exerciseLogs.ID,
		ExerciseId: exerciseLogs.ExerciseID,
		UserId:     exerciseLogs.UserID,
		SetCount:   exerciseLogs.SetCount,
		RepCount:   exerciseLogs.RepCount,
		Weight:     exerciseLogs.Weight,
		CreatedAt:  exerciseLogs.CreatedAt,
	}

	return resp
}
