package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	personaldata.Personal
	Steps        int
	TrainingType string
	Duration     time.Duration
}

// Parse парсит строку с данными формата "3456,Ходьба,3h00m"
// и записывает данные в соответствующие поля структуры Training.
func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return fmt.Errorf("conversion error: %w", err) // Проверка на кол-во параметров (3)
	}
	stepsCheck := strings.TrimSpace(parts[0])
	steps, err := strconv.Atoi(stepsCheck)
	if stepsCheck != parts[0] {
		return fmt.Errorf("conversion error: %w", err)
	}
	if err != nil || steps <= 0 {
		return fmt.Errorf("conversion error: %w", err)
	}
	durationCheck := strings.TrimSpace(parts[2])
	if durationCheck != parts[2] {
		return fmt.Errorf("conversion error: %w", err)
	}
	duration, err := time.ParseDuration(durationCheck)
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("conversion error: %w", err)
	}
	t.Steps = steps
	t.TrainingType = parts[1]
	t.Duration = duration
	return
}

// ActionInfo формирует и возвращает строку с данными о тренировке, исходя из того, какой тип тренировки был передан.
func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	averageSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var (
		calories float64
		err      error
	)
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
	}

	if err != nil {
		return "", fmt.Errorf("conversion error: %w", err)
	}

	result := fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, t.TrainingType, t.Duration.Hours(), distance, averageSpeed, calories)
	return result, nil
}
