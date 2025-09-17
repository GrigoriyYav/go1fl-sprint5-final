package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("invalid steps value: %d (must be positive)", steps)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("invalid weight value: %.2f (must be positive)", weight)
	}

	if height <= 0 {
		return 0, fmt.Errorf("invalid height value: %.2f (must be positive)", height)
	}

	if duration <= time.Duration(0) {
		return 0, fmt.Errorf("invalid duration value: %v (must be positive)", duration)
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	return calories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("invalid steps value for running: %d (must be positive)", steps)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("invalid weight value for running: %.2f (must be positive)", weight)
	}

	if height <= 0 {
		return 0, fmt.Errorf("invalid height value for running: %.2f (must be positive)", height)
	}

	if duration <= time.Duration(0) {
		return 0, fmt.Errorf("invalid duration value for running: %v (must be positive)", duration)
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= time.Duration(0) {
		return 0
	}

	distance := Distance(steps, height)

	hours := duration.Hours()

	averageSpeed := distance / hours

	return averageSpeed
}

func Distance(steps int, height float64) float64 {
	strideLength := stepLengthCoefficient * height
	return strideLength * float64(steps) / mInKm
}
