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
	//lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	stepsActivityTime := strings.Split(data, ",")
        if len(stepsActivityTime) != 3{
                return 0, "", time.Duration(0), errors.New("invalid data")
        }
        steps, err := strconv.Atoi(stepsActivityTime[0])
        if err != nil{
                return 0, "", time.Duration(0), err
        }
        if steps <= 0{
                return 0, "", time.Duration(0), errors.New("zero steps")
        }
        duration, err := time.ParseDuration(stepsActivityTime[2])
        if err != nil{
                return 0, "", time.Duration(0), err
        }
		if duration <= time.Duration(0){
		return 0, "", time.Duration(0), errors.New("zero duration")
		}	
	activity := stepsActivityTime[1]
        return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	stepSize := height * stepLengthCoefficient
	distance := float64(steps) * stepSize / float64(mInKm)
	return distance
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= time.Duration(0){
		return 0
	}
	distance := distance(steps, height)
	meanSpeed := distance / (duration.Hours())
	return meanSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, duration, err := parseTraining(data)
	if err != nil{
		log.Println(err)
	}
	var output string
	switch activity{
		case "Ходьба": 
			distance := distance(steps, height)
			meanSpead := meanSpeed(steps, height, duration)
			calories, err := WalkingSpentCalories(steps, weight, height, duration)
			if err != nil{
				return "", err
			}
			output = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, duration.Hours(), distance, meanSpead, calories)
		case "Бег":

			distance := distance(steps, height)
			meanSpead := meanSpeed(steps, height, duration)
			calories, err := RunningSpentCalories(steps, weight, height, duration)
			if err != nil{
				return "", err
			}
			output = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, duration.Hours(), distance, meanSpead, calories)
		default:
			return "", errors.New("неизвестный тип тренировки")
	}
	return output, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0{
		return 0, errors.New("invalid number of steps")
	}
	if weight <= 0{
		return 0, errors.New("invalid number of weight")
	}
	if height <= 0{
		return 0, errors.New("invalid number of height")
	}
	if duration <= time.Duration(0){
		return 0, errors.New("invalid duration")
	}
	meanSpeed := meanSpeed(steps, height, duration)
	minDuration := duration.Minutes()
	calories := meanSpeed * minDuration * weight / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0{
		return 0, errors.New("invalid number of steps")
	}
	if weight <= 0{
		return 0, errors.New("invalid number of weight")
	}
	if height <= 0{
		return 0, errors.New("invalid number of height")
	}
	if duration <= time.Duration(0){
		return 0, errors.New("invalid duration")
	}
	meanSpeed := meanSpeed(steps, height, duration)
	minDuration := duration.Minutes()
	calories := meanSpeed * minDuration * weight / minInH * walkingCaloriesCoefficient
	return calories, nil
}