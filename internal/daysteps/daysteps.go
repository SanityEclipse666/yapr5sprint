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
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	// Делим строку на слайс, проверяем на равенство двум (2 парамаетра)
	values := strings.Split(datastring, ",")
	if len(values) != 2 {
		return fmt.Errorf("invalid string format: expected 2 elemets, have %d", len(values))
	}

	// Преобразуем количество шагов в int
	stepsStr := values[0]
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("steps conversion error: %w", err)
	}
	// Проверяем количество шагов (должно быть больше 0)
	if steps <= 0 {
		return errors.New("steps count must be higher than 0")
	}
	ds.Steps = steps //

	// Преобразуем продолжительность
	durationStr := values[1]
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("duration conversion error: %w", err)
	}
	// Проверяем длительность (должна быть больше 0)
	if duration <= 0 {
		return errors.New("duration must be more than 0")
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	// Вычисляем дистанцию
	distKM := spentenergy.Distance(ds.Steps, ds.Height)

	// Вычисляем количество потраченных калорий
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", fmt.Errorf("calories calculation error: %w", err)
	}

	// Создаем строку ответа
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distKM, calories), nil
}
