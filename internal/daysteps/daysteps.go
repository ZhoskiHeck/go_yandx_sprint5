package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// Разделяем строку на части
	parts := strings.Split(datastring, ",")

	// Проверяем количество частей
	if len(parts) != 2 {
		return errors.New("неверный формат строки, ожидается 2 части: шаги, продолжительность")
	}

	// Сохраняем оригинальную строку для проверки пробелов
	originalStepsStr := parts[0]
	stepsStr := strings.TrimSpace(originalStepsStr)

	// Проверяем на пустое значение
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

	// Проверка на положительное кол-во шагов!
	if steps <= 0 {
		return errors.New("количество шагов должно быть положительным")
	}

	ds.Steps = steps

	// Проверяем на пустое значение
	durationStr := strings.TrimSpace(parts[1])
	if durationStr == "" {
		return errors.New("продолжительность не может быть пустой")
	}

	// Парсим продолжительность
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("ошибка парсинга продолжительности: %v", err)
	}

	// Проверка на положительное значение!
	if duration <= 0 {
		return errors.New("продолжительность должна быть положительной")
	}

	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// Вычисляем дистанцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	// Вычисляем количество сожжённых калорий
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	// Формируем строку с информацией
	info := fmt.Sprintf("Количество шагов: %d.\n", ds.Steps)
	info += fmt.Sprintf("Дистанция составила %.2f км.\n", distance)
	info += fmt.Sprintf("Вы сожгли %.2f ккал.\n", calories)

	return info, nil
}
