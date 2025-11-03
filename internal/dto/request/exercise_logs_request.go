package request

type CreateExerciseLogsRequest struct {
	ExerciseId string  `json:"exercise_id" validate:"required"`
	SetCount   int     `json:"set_count" validate:"required,gt=0"`
	RepCount   int     `json:"rep_count" validate:"required,gt=0"`
	Weight     float64 `json:"weight" validate:"required,gte=0"`
}
