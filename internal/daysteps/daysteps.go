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
	stepsAndTime := strings.Split(data, ",")
	if len(stepsAndTime) != 2{
		return 0, time.Duration(0), errors.New("invalid data")
	}
	steps, err := strconv.Atoi(stepsAndTime[0])
	if err != nil{
		return 0, time.Duration(0), err
	}
	if steps <= 0{
		return 0, time.Duration(0), errors.New("zero steps")
	}
	duration, err := time.ParseDuration(stepsAndTime[1])
	if err != nil{
		return 0, time.Duration(0), err
	}
	if duration <= time.Duration(0){
		return 0,  time.Duration(0), errors.New("zero duration")
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil{
		fmt.Println(err)
		return ""
	}
	mDistance := float64(steps) * stepLength
	kmDistance := mDistance / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil{
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, kmDistance, calories)
}
