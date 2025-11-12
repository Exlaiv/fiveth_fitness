// daysteps реализуется функционал для парсинга строки
// с данными о прогулках и формирования строки с информацией о них.
package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	personaldata.Personal
	Steps    int
	Duration time.Duration
}

// Parse парсит строку с данными формата "678,0h50m"
// и записывает данные в соответствующие поля структуры DaySteps.
func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("conversion error: invalid format") // Проверка на наличие двух параметров.
	}
	stepsCheck := strings.TrimSpace(parts[0])
	if stepsCheck != parts[0] {
		return fmt.Errorf("conversion error: %w", err)
	}
	if stepsCheck == "" || stepsCheck == "-" || stepsCheck == "+" {
		return fmt.Errorf("conversion error: empty steps value") // Отсеивание пустых или значений со знаками.
	}
	if cut, ok := strings.CutPrefix(stepsCheck, "+"); ok { // Обрезка "+".
		stepsCheck = cut
	}
	if stepsCheck == "" {
		return fmt.Errorf("conversion error: only '+' sign") // Проверка на одиночный "+".
	}
	for _, char := range stepsCheck {
		if char < '0' || char > '9' { // Проверка на отсутствие лишних данных, помимо 0..9.
			return fmt.Errorf("conversion error: invalid steps format")
		}
	}
	steps, err := strconv.Atoi(stepsCheck)
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("conversion error: steps must be positive")
	}
	durationCheck := strings.TrimSpace(parts[1])
	if durationCheck != parts[1] {
		return fmt.Errorf("conversion error: spaces in duration")
	}
	if durationCheck == "" {
		return fmt.Errorf("conversion error: empty duration")
	}
	if durationCheck != parts[1] {
		return fmt.Errorf("conversion error: %w", err)
	}

	if !strings.ContainsAny(durationCheck, "hm") { // Проверка на недопустимые единицы измерения во времени.
		return fmt.Errorf("conversion error: invalid duration format") // Искал функционал strings.ContainsAny - спасибо уроку по библиотекам.
	}

	for i := 0; i < len(durationCheck)-1; i++ {
		if durationCheck[i] >= '0' && durationCheck[i] <= '9' && durationCheck[i+1] == ' ' { // Проверка на пробелы между числом и единицей.
			return fmt.Errorf("conversion error: space between number and unit")
		}
	}
	duration, err := time.ParseDuration(durationCheck)
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("conversion error: non-positive duration")
	}
	ds.Steps = steps
	ds.Duration = duration
	return nil
}

// ActionInfo возвращает строку с данными о прогулке.
func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("conversion error: %w", err)
	}

	result := fmt.Sprintf(`Количество шагов: %d.
Дистанция составила %.2f км.
Вы сожгли %.2f ккал.
`, ds.Steps, distance, calories)
	return result, nil
}
