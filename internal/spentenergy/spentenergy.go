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
	// Проверка параметров на корректность
	if steps <= 0 {
		return 0, errors.New("steps count must be positive")
	}
	if weight <= 0 {
		return 0, errors.New("weight must be positive")
	}
	if height <= 0 {
		return 0, errors.New("height must be positive")
	}
	if duration <= 0 {
		return 0, errors.New("duration must be positive")
	}
	// Рассчитываем среднюю скорость
	speed := MeanSpeed(steps, height, duration)
	// Рассчитываем количество калорий
	durationInMinutes := duration.Minutes()
	calories := (weight * speed * durationInMinutes) / minInH
	// Умножаем на корректирующий коэффициент
	calories = calories * walkingCaloriesCoefficient

	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	// Проверка параметров на корректность
	if steps <= 0 {
		return 0, errors.New("steps count must be positive")
	}
	if weight <= 0 {
		return 0, errors.New("weight must be positive")
	}
	if height <= 0 {
		return 0, errors.New("height must be positive")
	}
	if duration <= 0 {
		return 0, errors.New("duration must be positive")
	}
	// Рассчитываем среднюю скорость
	speed := MeanSpeed(steps, height, duration)
	// Рассчитываем количество калорий
	durationInMinutes := duration.Minutes()
	calories := (weight * speed * durationInMinutes) / minInH
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	// Если шаги меньше или равны нулю, возвращаем 0
	if steps <= 0 {
		return 0
	}

	// Если продолжительность меньше или равна нулю, возвращаем 0
	if duration <= 0 {
		return 0
	}
	// Вычисляем дистанцию
	dist := Distance(steps, height)
	// Вычисляем среднюю скорость (дистанцию делим на время в часах)
	return dist / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient
	// Рассчитываем дистанцию в метрах
	distanceMeters := float64(steps) * stepLength
	// Переводим дистанцию в километры
	distanceKM := distanceMeters / mInKm

	return distanceKM // Возвращаем дистанцию в километрах
}
