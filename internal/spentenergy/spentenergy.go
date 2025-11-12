// spentenergy функции для расчёта потраченных калорий при ходьбе, беге, а также функции для расчёта средней скорости и дистанции.
package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// WalkingSpentCalories возвращает количество калорий, потраченных при ходьбе, ошибку.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps < 0 {
		return 0, fmt.Errorf("conversion error")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("conversion error")
	}
	if height <= 0 {
		return 0, fmt.Errorf("conversion error")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("conversion error")
	}
	if steps > 0 && duration == 0 || steps == 0 && duration > 0 {
		return 0, fmt.Errorf("conversion error")
	}
	averageSpeed := MeanSpeed(steps, height, duration)
	result := ((duration.Minutes() * averageSpeed * weight) / minInH) * walkingCaloriesCoefficient
	return result, nil
}

// RunningSpentCalories возвращает количество калорий, потраченных при беге, ошибку.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps < 0 {
		return 0, fmt.Errorf("conversion error")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("conversion error")
	}
	if height <= 0 {
		return 0, fmt.Errorf("conversion error")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("conversion error")
	}
	if steps > 0 && duration == 0 || steps == 0 && duration > 0 {
		return 0, fmt.Errorf("conversion error")
	}
	averageSpeed := MeanSpeed(steps, height, duration)
	result := (duration.Minutes() * averageSpeed * weight) / minInH
	return result, nil
}

// MeanSpeed возвращает среднюю скорость.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 || duration <= 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()

}

// Distance возвращает дистанцию в километрах.
func Distance(steps int, height float64) float64 {
	return (height * stepLengthCoefficient * float64(steps)) / mInKm
}
