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
	// Проверка корректности входных параметров
	if steps < 0 {
		return 0, errors.New("количество шагов не может быть отрицательным")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть положительным")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть положительной")
	}

	// Рассчитываем среднюю скорость
	meanSpeed := MeanSpeed(steps, height, duration)

	// Если средняя скорость равна 0 (например, из-за проверок в MeanSpeed), возвращаем ошибку
	if meanSpeed == 0 {
		return 0, errors.New("не удалось рассчитать среднюю скорость")
	}

	// Переводим продолжительность в минуты
	durationInMinutes := duration.Minutes()

	// Рассчитываем базовое количество потраченных калорий
	baseCalories := (weight * meanSpeed * durationInMinutes) / minInH

	// Применяем корректирующий коэффициент для ходьбы
	calories := baseCalories * walkingCaloriesCoefficient

	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверка корректности входных параметров
	if steps < 0 {
		return 0, errors.New("количество шагов не может быть отрицательным")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть положительным")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть положительной")
	}

	// Рассчитываем среднюю скорость
	meanSpeed := MeanSpeed(steps, height, duration)

	// Если средняя скорость равна 0, возвращаем ошибку
	if meanSpeed == 0 {
		return 0, errors.New("не удалось рассчитать среднюю скорость")
	}

	// Переводим продолжительность в минуты
	durationInMinutes := duration.Minutes()

	// Рассчитываем количество потраченных калорий
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// Проверка на отрицательное количество шагов
	if steps < 0 {
		return 0
	}

	// Проверка, что продолжительность больше 0
	if duration <= 0 {
		return 0
	}

	// Вычисляем дистанцию с помощью функции Distance()
	distance := Distance(steps, height)

	// Переводим продолжительность в часы
	durationInHours := duration.Hours()

	// Вычисляем среднюю скорость
	speed := distance / durationInHours

	return speed
}

func Distance(steps int, height float64) float64 {
	// Рассчитываем длину шага
	stepLength := height * stepLengthCoefficient

	// Рассчитываем дистанцию в метрах и переводим в километры
	distance := (float64(steps) * stepLength) / mInKm

	return distance
}
