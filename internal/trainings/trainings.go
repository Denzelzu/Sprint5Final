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

// TODO: реализовать функцию
func (t *Training) Parse(datastring string) (err error) {

	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return errors.New("ожидалось 3 значения (шаги, тип тренировки, длительность) при разделении строки")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("неверный формат для количества шагов")
	}
	if steps <= 0 {
		return errors.New("количество шагов должно быть больше нуля")
	}
	t.Steps = steps
	t.TrainingType = parts[1]
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return errors.New("неверный формат для длительности тренировки")
	}
	if duration <= 0 {
		return errors.New("длительность тренировки должна быть больше нуля")
	}
	t.Duration = duration
	return nil
}

// TODO: реализовать функцию
func (t Training) ActionInfo() (string, error) {

	distance := spentenergy.Distance(t.Steps, t.Personal.Height)

	averageSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	var Calories float64
	var err error
	switch t.TrainingType {
	case "Ходьба":
		Calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
	case "Бег":
		Calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, averageSpeed, Calories)
	return result, nil
}
