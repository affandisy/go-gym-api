package response

import "graded-challenge-p2w3/internal/domain"

type BMIResponse struct {
	FullName string  `json:"full_name"`
	Weight   float64 `json:"weight"`
	Height   float64 `json:"height"`
	Bmi      float64 `json:"bmi"`
}

func ToBMIResponse(bmi *domain.BMI) BMIResponse {
	return BMIResponse{
		FullName: bmi.FullName,
		Weight:   bmi.Weight,
		Height:   bmi.Height,
		Bmi:      bmi.Bmi,
	}
}
