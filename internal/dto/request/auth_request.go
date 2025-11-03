package request

type RegisterRequest struct {
	Email    string  `json:"email" validate:"required,email"`
	FullName string  `json:"full_name" validate:"required,min=3"`
	Password string  `json:"password" validate:"required,min=6"`
	Weight   float64 `json:"weight" validate:"required"`
	Height   float64 `json:"height" validate:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}
