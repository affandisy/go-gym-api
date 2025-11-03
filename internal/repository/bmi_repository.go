package repository

import (
	"encoding/json"
	"fmt"
	"graded-challenge-p2w3/internal/domain"
	"io"
	"net/http"
)

type BMIRepository interface {
	CalculateBMI(user domain.User) (*domain.BMI, error)
}

type RapidAPIClient struct {
	APIKey string
	Host   string
}

func NewRapidAPIClient(apiKey, host string) *RapidAPIClient {
	return &RapidAPIClient{
		APIKey: apiKey,
		Host:   host,
	}
}

func (r *RapidAPIClient) CalculateBMI(user domain.User) (*domain.BMI, error) {
	heightMeter := user.Height / 100

	// body-mass-index-bmi-calculator.p.rapidapi.com
	url := fmt.Sprintf(
		"https://%s/metric?weight=%.2f&height=%.2f",
		r.Host,
		user.Weight,
		heightMeter,
	)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}

	req.Header.Add("X-RapidAPI-Key", r.APIKey)
	req.Header.Add("X-RapidAPI-Host", r.Host)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to call api with status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read body response: %w", err)
	}

	var apiResponse struct {
		Bmi float64 `json:"bmi"`
	}
	if err := json.Unmarshal(body, &apiResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal: %w", err)
	}

	bmiResult := &domain.BMI{
		FullName: user.FullName,
		Weight:   user.Weight,
		Height:   user.Height,
		Bmi:      apiResponse.Bmi,
	}

	return bmiResult, nil
}
