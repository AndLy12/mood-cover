package benchmark

import "time"

// Timer позволяет проверить расчёт ускорения на заданных длительностях.
type Timer interface {
	Now() time.Time
	Since(time.Time) time.Duration
}

// Clock измеряет фактическое время рендера.
type Clock struct{}

// Now фиксирует начало замера.
func (Clock) Now() time.Time { return time.Now() }

// Since возвращает время, прошедшее с начала замера.
func (Clock) Since(start time.Time) time.Duration { return time.Since(start) }
