package response

import (
	"graded-challenge-p2w3/internal/domain"
	"time"
)

type ExerciseResponse struct {
	ID          uint      `json:"id"`
	WorkoutID   uint      `json:"workout_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

func ToExerciseResponse(exercise *domain.Exercise) ExerciseResponse {
	resp := ExerciseResponse{
		ID:          exercise.ID,
		WorkoutID:   exercise.WorkoutID,
		Name:        exercise.Name,
		Description: exercise.Description,
		CreatedAt:   exercise.CreatedAt,
	}

	return resp
}
