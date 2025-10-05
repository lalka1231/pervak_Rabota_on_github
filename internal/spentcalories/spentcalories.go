package spentcalories

import (
	"errors"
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
	chast := strings.Split(data, ",")
	if len(chast) != 3 {
		return 0, "", 0, errors.New("Ошибка, неверные данные")
	}
	steps, err := strconv.Atoi(chast[0])
	if err != nil || steps <= 0 {
		return 0, "", 0, errors.New("Ошибка не коректное число шагов")
	}
	typeTraning := chast[1]
	duration, err := time.ParseDuration(chast[2])
	if err != nil {
		return 0, "", 0, errors.New("Ошибка не коректное число времени")
	}
	return steps, typeTraning, duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLen := stepLengthCoefficient * height
	distM := float64(steps) * stepLen
	distKm := distM / mInKm
	return distKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	dist := distance(steps, height)
	hours := duration.Hours()
	if hours == 0 {
		return 0
	}
	speed := dist / hours
	return speed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, trainingType, duration, err := parseTraining(data)
	if err != nil {
		return "", err
	}
	var calories float64
	switch trainingType {
	case "ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	case "бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}
	dist := distance(steps, height)
	speed := meanSpeed(steps, height, duration)
	result := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f", trainingType, duration.Hours(), dist, speed, calories)
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("Ошибка неверные данные для расчета бега")
	}
	speed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	calories := (weight * speed * minutes) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("Ошибка неверные данные для расчета ходьбы")
	}
	speed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	calories := (weight * speed * minutes) / minInH * walkingCaloriesCoefficient

	return calories, nil
}
