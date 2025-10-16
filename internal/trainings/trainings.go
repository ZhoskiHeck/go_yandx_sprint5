package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// Разделяем строку на части
	parts := strings.Split(datastring, ",")

	// Проверяем количество частей
	if len(parts) != 3 {
		return errors.New("неверный формат строки, ожидается 3 части: шаги, тип, продолжительность")
	}

	// Сохраняем оригинальную строку для проверки пробелов
	originalStepsStr := parts[0]
	stepsStr := strings.TrimSpace(originalStepsStr)

	// Проверяем количество шагов на пустое значение
	if stepsStr == "" {
		return errors.New("количество шагов не может быть пустым")
	}

	// Проверяем на наличие пробелов в начале или конце
	if strings.HasPrefix(originalStepsStr, " ") || strings.HasSuffix(originalStepsStr, " ") {
		return errors.New("неверный формат шагов: пробелы не допускаются")
	}

	// Парсим количество шагов
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("ошибка парсинга шагов: %v", err)
	}

	// Проверяем кол-во шагов на положительное значение
	if steps <= 0 {
		return errors.New("количество шагов должно быть положительным")
	}

	t.Steps = steps

	// Проверяем тип тренировки на пустое значение
	trainingType := strings.TrimSpace(parts[1])
	if trainingType == "" {
		return errors.New("тип тренировки не может быть пустым")
	}

	// Сохраняем тип тренировки
	t.TrainingType = trainingType

	// Проверяем продолжительность на пустое значение
	durationStr := strings.TrimSpace(parts[2])
	if durationStr == "" {
		return errors.New("продолжительность не может быть пустой")
	}

	// Парсим продолжительность
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("ошибка парсинга продолжительности: %v", err)
	}

	// Проверяем продолжительность на положительное значение
	if duration <= 0 {
		return errors.New("продолжительность должна быть положительной")
	}

	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// Вычисляем дистанцию
	distance := spentenergy.Distance(t.Steps, t.Height)

	// Вычисляем среднюю скорость
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	// Вычисляем калории в зависимости от типа тренировки
	var calories float64
	var err error

	switch strings.ToLower(t.TrainingType) {
	case "бег", "run":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "ходьба", "walk":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	// Формируем строку с информацией
	info := fmt.Sprintf("Тип тренировки: %s\n", t.TrainingType)
	info += fmt.Sprintf("Длительность: %.2f ч.\n", t.Duration.Hours())
	info += fmt.Sprintf("Дистанция: %.2f км.\n", distance)
	info += fmt.Sprintf("Скорость: %.2f км/ч\n", speed)
	info += fmt.Sprintf("Сожгли калорий: %.2f\n", calories)

	return info, nil
}
