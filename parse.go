package daysteps

import(
	"strings"
	"strconv"
	"time"
	"fmt"
	"errors"
)

func parsePackage(data string) (int, time.Duration, error) {

parts := strings.Split(data, ",")
if len(parts) != 2 {
	return 0, 0, fmt.Errorf("неверный формат данных")
}
steps, err := strconv.Atoi(parts[0])
if err != nil {
	return 0, 0, err
}
if steps <=  0 {
	return 0, 0, err
}
duration, err := time.ParseDuration(parts[1])
if err != nil {
	return 0, 0, err
}
return steps, duration, nil
}
func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		return ""
	}

	distanceMeters := float64(steps) * stepLength
	distanceKm := distanceMeters / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}
	return fmt.Sprintf("Количество шагов %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.", steps, distanceKm, calories)

}
func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("invalid data format")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
    return 0, "", 0, err
}
duration, err := time.ParseDuration(parts[2])

if err != nil {
    return 0, "", 0, err
}
return steps, activity, duration, nil
}
func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distanceMeters := float64(steps) * stepLength
	return distanceMeters / mInKm
}
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
    return 0, fmt.Errorf("invalid input data")
}
speed := meanSpeed(steps, height, duration)
timeMinutes := duration.Minutes()
spentCalories := (weight * speed * timeMinutes) / minInH
return spentCalories
}
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("invalid input data")
	}
	speed := meanSpeed(steps, height, duration)
	timeMinutes := duration.Minutes()
	spentCalories := (weight * speed * timeMinutes) / minInH
	return spentCalories * WalkingCaloriesCoefficient

}
func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	switch activity {
	case "Бег":
	spentCalories, err = RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return "", err
	}
case "Ходьба":
	spentCalories, err = WalkingCaloriesCoefficient(steps, weight, height, duration)
	if err != nil {
		return "", err
	}
default:
	return "", fmt.Errorf("неизвестный тип тренировки")

	}
	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км/ч\nСожгли калорий: %.2f",
		activity,
		duration.Hours(),
		distanceKm,
		speed, 
		spentCalories,
	), nil
}




