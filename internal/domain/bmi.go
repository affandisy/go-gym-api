package domain

type BMI struct {
	FullName string  `json:"full_name"`
	Weight   float64 `json:"weight"`
	Height   float64 `json:"height"`
	Bmi      float64 `json:"bmi"`
}
