package request

type CreateExerciseRequest struct {
	WorkoutId   string `json:"workout_id" validate:"required"`
	Name        string `json:"name" validate:"required"`
	Description string `json:"description" validate:"required"`
}
