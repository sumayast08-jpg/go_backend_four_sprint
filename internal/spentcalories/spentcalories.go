package spentcalories

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("invalid data format")
	}

	steps, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("некорректное количество шагов")
	}
	if err != nil || steps <= 0 {
		return 0, "", 0, fmt.Errorf("invalid steps")
	}

	activity := strings.TrimSpace(parts[1])
	if activity != "Бег" && activity != "Ходьба" {
		return 0, "", 0, fmt.Errorf("неизвестный тип тренировки")
	}

	duration, err := time.ParseDuration(strings.TrimSpace(parts[2]))
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("некорректная продолжительность")
	}
	if err != nil || duration <= 0 {
		return 0, "", 0, fmt.Errorf("invalid duration")
	}

	return steps, activity, duration, nil


}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient
	distanceMeters := float64(steps) * stepLength
	return distanceMeters / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	distance := distance(steps, height)
	return distance / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		return "", err
	}
	var spentCalories float64
	if activity != "Бег" && activity != "Ходьба" {
    return "", fmt.Errorf("неизвестный тип тренировки")
}
	switch activity {
	case "Бег":
	spentCalories, err = RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return "", err
	}
case "Ходьба":
	spentCalories, err = WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return "", err
	}
default:
	return "", fmt.Errorf("неизвестный тип тренировки")

	}
	distanceKm := distance(steps, height)
	speed := meanSpeed(steps, height, duration)
	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity,
		duration.Hours(),
		distanceKm,
		speed,
		spentCalories,
	), nil
}


func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
    return 0, fmt.Errorf("invalid input data")
}
speed := meanSpeed(steps, height, duration)
timeMinutes := duration.Minutes()
spentCalories := (weight * speed * timeMinutes) / minInH
return spentCalories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("invalid input data")
	}
	speed := meanSpeed(steps, height, duration)
	timeMinutes := duration.Minutes()
	spentCalories := (weight * speed * timeMinutes) / minInH
	return spentCalories * walkingCaloriesCoefficient, nil

}
