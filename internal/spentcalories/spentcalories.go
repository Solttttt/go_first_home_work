package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, errors.New("not 3 parts")
	}

	partSteps := parts[0]
	typeActivity := parts[1]
	partDuration := parts[2]

	steps, okSteps := strconv.Atoi(partSteps)
	if okSteps != nil || steps <= 0 {
		return 0, "", 0, errors.New("can't parse steps")
	}

	duration, okDuration := time.ParseDuration(partDuration)
	if okDuration != nil || duration <= 0 {
		return 0, "", 0, errors.New("can't parse duration")
	}
	return steps, typeActivity, duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distanceInM := float64(steps) * stepLength
	distanceInKm := distanceInM / mInKm
	return distanceInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)

	hours := duration.Hours()
	averageSpeed := dist / hours

	return averageSpeed
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("can't count calories, need steps")
	}
	if weight <= 0 {
		return 0, errors.New("can't count calories, need weight")
	}
	if height <= 0 {
		return 0, errors.New("can't count calories, need height")
	}
	if duration <= 0 {
		return 0, errors.New("can't count calories, need duration")
	}

	averageSpeed := meanSpeed(steps, height, duration)
	minute := duration.Minutes()

	caloriesRunning := (weight * averageSpeed * minute) / minInH

	return caloriesRunning, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	caloriesRunning, errCalories := RunningSpentCalories(steps, weight, height, duration)

	caloriesWalking := caloriesRunning * walkingCaloriesCoefficient

	return caloriesWalking, errCalories
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, typeActivity, duration, errPars := parseTraining(data)
	if errPars != nil {
		log.Println(errPars)
		return "", errPars
	}

	var calories float64
	var errCalories error
	switch {
	case typeActivity == "Бег":
		calories, errCalories = RunningSpentCalories(steps, weight, height, duration)
	case typeActivity == "Ходьба":
		calories, errCalories = WalkingSpentCalories(steps, weight, height, duration)
	default:
		calories = 0
		errCalories = errors.New("неизвестный тип тренировки")
	}

	if errCalories != nil {
		log.Println(errCalories)
		return "", errCalories
	}

	dist := distance(steps, height)
	averageSpeed := meanSpeed(steps, height, duration)
	durationHours := duration.Hours()

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", typeActivity, durationHours, dist, averageSpeed, calories)
	return result, nil
}
