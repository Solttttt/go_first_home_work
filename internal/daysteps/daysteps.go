package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, errors.New("not 2 parts")
	}

	partSteps := parts[0]
	partDuration := parts[1]

	steps, okSteps := strconv.Atoi(partSteps)
	if okSteps != nil || steps <= 0 {
		return 0, 0, errors.New("can't parse steps")
	}

	duration, okDuration := time.ParseDuration(partDuration)
	if okDuration != nil || duration <= 0 {
		return 0, 0, errors.New("can't parse duration")
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, errPars := parsePackage(data)
	if errPars != nil {
		fmt.Println(errPars)
		return ""
	}

	if steps == 0 {
		return ""
	}

	distanceInM := float64(steps) * stepLength
	distanseInKm := distanceInM / float64(mInKm)

	calories, errCalories := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if errCalories != nil {
		fmt.Println(errCalories)
		return ""
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanseInKm, calories)
	return result
}
