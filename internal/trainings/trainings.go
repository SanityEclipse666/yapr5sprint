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
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	// Делим строку на слайс, проверяем на равенство трем
	values := strings.Split(datastring, ",")
	if len(values) != 3 {
		return fmt.Errorf("invalid string format: expected 3 elements, have %d", len(values))
	}
	// Преобразуем шаги в int
	stepsStr := values[0]
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("steps conversion error: %w", err)
	}
	// Проверяем количество шагов, должно быть больше 0
	if steps <= 0 {
		return errors.New("steps count must be higher than 0")
	}
	// Сохранение шагов в структуру
	t.Steps = steps
	// Сохраняем активность в структуру
	t.TrainingType = strings.TrimSpace(values[1])
	// Преобразуем продолжительность
	durationStr := values[2]
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("duration conversion error: %w", err)
	}
	// Проверяем длительность, она должна быть больше нуля
	if duration <= 0 {
		return errors.New("duration must be more that 0")
	}
	// Сохранение продолжительности в структуру
	t.Duration = duration

	return nil // Возвращаем nil для ошибки
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	// Вычисляем дистанцию
	distKM := spentenergy.Distance(t.Steps, t.Personal.Height)
	// Вычисляем скорость
	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	// Рассчет калорий через конструкцию switch/case
	var calories float64
	var err error                            //  Локальная переменная для ошибки
	switch strings.ToLower(t.TrainingType) { //  Используем  strings.ToLower
	case "ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration) //  Вызываем фунцию WalkingSpentCalories
		if err != nil {
			return "", fmt.Errorf("calculating calories while walking error: %w", err)
		}
	case "бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration) //  Вызываем функцию RunningSpentCalories
		if err != nil {
			return "", fmt.Errorf("calculating calories whlie running errors: %w", err)
		}
	default:
		return "", errors.New("unknown training type")
	}
	// Строка ответа
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distKM,
		speed,
		calories), nil
}
