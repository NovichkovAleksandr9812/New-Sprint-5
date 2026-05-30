package spentenergy

import (
	"time"
	"errors"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0.0 || height <= 0.0 || duration <= 0 {
		return 0.0, errors.New("не верные параметры")
	}
	speed := MeanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	return (weight * speed * minutes) / float64(minInH) * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0.0 || height <= 0.0 || duration <= 0 {
		return 0.0, errors.New("не верные параметры")
	}
	speed := MeanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	return (weight * speed * minutes) / float64(minInH), nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || duration <= 0 {
		return 0.0
	}
	distance := Distance(steps, height)
	hours := duration.Hours()
	return distance / hours
}

func Distance(steps int, height float64) float64 {
	if steps <= 0 {
		return 0.0
	}
	return height * stepLengthCoefficient * float64(steps) / mInKm
}
