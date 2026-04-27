package pkg

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// normalizeDateForCreate приводит дату к валидному значению для записи в БД.
func normalizeDateForCreate(dateValue, repeat string) (string, error) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if strings.TrimSpace(dateValue) == "" || dateValue == "today" {
		return today.Format("20060102"), nil
	}

	taskDate, err := time.Parse("20060102", dateValue)
	if err != nil {
		return "", errors.New("дата имеет неверный формат")
	}

	if taskDate.Before(today) {
		if strings.TrimSpace(repeat) == "" {
			return today.Format("20060102"), nil
		}
		nextDate, err := NextDate(today, taskDate.Format("20060102"), repeat)
		if err != nil {
			return "", err
		}
		return nextDate, nil
	}

	return taskDate.Format("20060102"), nil
}

// validateRepeatForTask проверяет формат правила повторения.
func validateRepeatForTask(repeat string) error {
	repeat = strings.TrimSpace(repeat)
	if repeat == "" {
		return nil
	}

	parts := strings.Fields(repeat)
	if len(parts) == 1 && parts[0] == "y" {
		return nil
	}
	if len(parts) == 2 && parts[0] == "d" {
		days, err := strconv.Atoi(parts[1])
		if err == nil && days >= 1 && days <= 400 {
			return nil
		}
	}
	if len(parts) == 2 && parts[0] == "w" {
		_, err := parseWeekdays(parts[1])
		if err == nil {
			return nil
		}
	}
	if (len(parts) == 2 || len(parts) == 3) && parts[0] == "m" {
		if _, err := parseMonthDays(parts[1]); err != nil {
			return errors.New("неверный формат правила повторения")
		}
		if len(parts) == 3 {
			if _, err := parseMonths(parts[2]); err != nil {
				return errors.New("неверный формат правила повторения")
			}
		}
		return nil
	}
	return errors.New("неверный формат правила повторения")
}

// validateTaskID проверяет, что id заполнен и является положительным числом.
func validateTaskID(rawID string) (int64, error) {
	idStr := strings.TrimSpace(rawID)
	if idStr == "" {
		return 0, errors.New("не указан идентификатор")
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("неверный идентификатор")
	}

	return id, nil
}
