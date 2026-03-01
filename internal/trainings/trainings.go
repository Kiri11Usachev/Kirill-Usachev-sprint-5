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

var (
	ErrInvalidFormat        = errors.New("неверный формат данных тренировки")
	ErrInvalidSteps         = errors.New("некорректное количество шагов")
	ErrInvalidDuration      = errors.New("некорректная продолжительность")
	ErrUnknownTrainingType  = errors.New("неизвестный тип тренировки")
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
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return ErrInvalidFormat
	}

	stepsStr := parts[0]
	ttype := parts[1]
	durStr := parts[2]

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

	t.Steps = steps
	t.TrainingType = ttype
	t.Duration = dur
	return nil
}


func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error

	switch t.TrainingType {
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", ErrUnknownTrainingType
	}
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		speed,
		calories,
	)

	return result, nil
}
