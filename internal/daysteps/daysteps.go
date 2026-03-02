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

var (
	ErrInvalidFormat   = errors.New("неверный формат данных прогулки")
	ErrInvalidSteps    = errors.New("некорректное количество шагов")
	ErrInvalidDuration = errors.New("некорректная продолжительность")
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return ErrInvalidFormat
	}

	stepsStr := parts[0]
	durStr := parts[1]

	steps, err := strconv.Atoi(stepsStr)
	if err != nil || steps <= 0 {
		return ErrInvalidSteps
	}

	if strings.Contains(durStr, "-") && !strings.HasPrefix(durStr, "-") {
		return ErrInvalidDuration
	}

	dur, err := time.ParseDuration(durStr)
	if err != nil || dur <= 0 {
		return ErrInvalidDuration
	}

	ds.Steps = steps
	ds.Duration = dur
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	// Дистанция 
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	// Калории
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	)

	return result, nil
}
