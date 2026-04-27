package pkg

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// NextDate возвращает первую дату выполнения, которая строго больше now.
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if strings.TrimSpace(repeat) == "" {
		return "", errors.New("не указано правило повторения")
	}

	start, err := time.Parse("20060102", dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Fields(strings.TrimSpace(repeat))
	if len(parts) == 0 {
		return "", errors.New("неверный формат правила повторения")
	}

	switch parts[0] {
	case "d":
		// Повтор через N дней.
		if len(parts) != 2 {
			return "", errors.New("неверный формат правила повторения")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days < 1 || days > 400 {
			return "", errors.New("неверный формат правила повторения")
		}
		start = start.AddDate(0, 0, days)
		for !start.After(now) {
			start = start.AddDate(0, 0, days)
		}
		return start.Format("20060102"), nil
	case "y":
		// Повтор каждый год.
		if len(parts) != 1 {
			return "", errors.New("неверный формат правила повторения")
		}
		start = start.AddDate(1, 0, 0)
		for !start.After(now) {
			start = start.AddDate(1, 0, 0)
		}
		return start.Format("20060102"), nil
	case "w":
		// Повтор по выбранным дням недели.
		if len(parts) != 2 {
			return "", errors.New("неверный формат правила повторения")
		}
		weekdays, err := parseWeekdays(parts[1])
		if err != nil {
			return "", err
		}
		start = start.AddDate(0, 0, 1)
		for i := 0; i < 3700; i++ {
			if start.After(now) && weekdays[goWeekdayToRule(start.Weekday())] {
				return start.Format("20060102"), nil
			}
			start = start.AddDate(0, 0, 1)
		}
		return "", errors.New("не удалось вычислить дату")
	case "m":
		// Повтор по дням месяца (+ опционально по месяцам).
		if len(parts) < 2 || len(parts) > 3 {
			return "", errors.New("неверный формат правила повторения")
		}
		days, err := parseMonthDays(parts[1])
		if err != nil {
			return "", err
		}
		months := [13]bool{}
		if len(parts) == 3 {
			months, err = parseMonths(parts[2])
			if err != nil {
				return "", err
			}
		}
		start = start.AddDate(0, 0, 1)
		for i := 0; i < 3700; i++ {
			if start.After(now) && monthMatches(start, months) && monthDayMatches(start, days) {
				return start.Format("20060102"), nil
			}
			start = start.AddDate(0, 0, 1)
		}
		return "", errors.New("не удалось вычислить дату")
	default:
		return "", errors.New("неверный формат правила повторения")
	}
}

// parseWeekdays парсит список дней недели (1..7).
func parseWeekdays(raw string) ([8]bool, error) {
	weekdays := [8]bool{}
	values := strings.Split(raw, ",")
	for _, value := range values {
		day, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || day < 1 || day > 7 {
			return weekdays, errors.New("неверный формат правила повторения")
		}
		weekdays[day] = true
	}
	return weekdays, nil
}

// parseMonthDays парсит список дней месяца (1..31, -1, -2).
func parseMonthDays(raw string) (map[int]bool, error) {
	days := map[int]bool{}
	values := strings.Split(raw, ",")
	for _, value := range values {
		num, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return nil, errors.New("неверный формат правила повторения")
		}
		if num == -1 || num == -2 || (num >= 1 && num <= 31) {
			days[num] = true
			continue
		}
		return nil, errors.New("неверный формат правила повторения")
	}
	return days, nil
}

// parseMonths парсит список месяцев (1..12).
func parseMonths(raw string) ([13]bool, error) {
	months := [13]bool{}
	values := strings.Split(raw, ",")
	for _, value := range values {
		month, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || month < 1 || month > 12 {
			return months, errors.New("неверный формат правила повторения")
		}
		months[month] = true
	}
	return months, nil
}

// goWeekdayToRule переводит time.Weekday в формат правила (1..7).
func goWeekdayToRule(day time.Weekday) int {
	if day == time.Sunday {
		return 7
	}
	return int(day)
}

// monthMatches проверяет ограничение по месяцам.
func monthMatches(date time.Time, allowed [13]bool) bool {
	for i := 1; i <= 12; i++ {
		if allowed[i] {
			return allowed[int(date.Month())]
		}
	}
	return true
}

// monthDayMatches проверяет ограничение по дню месяца.
func monthDayMatches(date time.Time, allowed map[int]bool) bool {
	if allowed[date.Day()] {
		return true
	}
	lastDay := daysInMonth(date.Year(), date.Month())
	if allowed[-1] && date.Day() == lastDay {
		return true
	}
	if allowed[-2] && date.Day() == lastDay-1 {
		return true
	}
	return false
}

// daysInMonth возвращает число дней в месяце.
func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
