package spentenergy

import (
	"errors"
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
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше нуля")
	}
	if weight <= 0 {
		return 0, errors.New("значение веса должно быть больше нуля")
	}
	if height <= 0 {
		return 0, errors.New("значение роста должно быть больше нуля")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть болше нуля")
	}
	averageSpeed := MeanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()
	totalSpentCalories := weight * averageSpeed * durationMinutes / float64(minInH)
	return totalSpentCalories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше нуля")
	}
	if weight <= 0 {
		return 0, errors.New("значение веса должно быть больше нуля")
	}
	if height <= 0 {
		return 0, errors.New("значение роста должно быть больше нуля")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть болше нуля")
	}

	averageSpeed := MeanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()
	totalSpentCalories := weight * averageSpeed * durationMinutes / float64(minInH)
	return totalSpentCalories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps <= 0 { // проверка на наличие шагов
		return 0
	}
	if duration <= 0 { // проверка на наличие продолжительности
		return 0
	}
	distance := Distance(steps, height) // вычисляем пройденное расстояние с помощью функции Distance
	return distance / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient
	totalStepsLength := stepLength * float64(steps)
	return totalStepsLength / float64(mInKm)
}
