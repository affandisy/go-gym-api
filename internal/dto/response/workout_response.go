package response

import (
	"graded-challenge-p2w3/internal/domain"
	"time"
)

type WorkoutResponse struct {
	ID          uint      `json:"id"`
	UserID      uint      `json:"user_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

func ToWorkoutResponse(workout *domain.Workout) WorkoutResponse {
	resp := WorkoutResponse{
		ID:          workout.ID,
		UserID:      workout.UserID,
		Name:        workout.Name,
		Description: workout.Description,
		CreatedAt:   workout.CreatedAt,
	}

	return resp
}
