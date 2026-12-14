package api

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func afterNow(date, now time.Time) bool {
	y1, m1, d1 := date.Date()
	y2, m2, d2 := now.Date()
	return time.Date(y1, m1, d1, 0, 0, 0, 0, time.UTC).After(time.Date(y2, m2, d2, 0, 0, 0, 0, time.UTC))
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("правило повторения не указано")
	}

	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("некорректная дата: %w", err)
	}

	parts := strings.Split(repeat, " ")
	rule := parts[0]

	switch rule {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("неверный формат правила d")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days < 1 || days > 400 {
			return "", errors.New("недопустимый интервал в днях (должен быть от 1 до 400)")
		}

		for {
			date = date.AddDate(0, 0, days)
			if afterNow(date, now) {
				break
			}
		}

	case "y":
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}

	case "w":
		if len(parts) != 2 {
			return "", errors.New("неверный формат правила w")
		}
		daysStr := strings.Split(parts[1], ",")
		var weekdays [8]bool
		for _, d := range daysStr {
			w, err := strconv.Atoi(d)
			if err != nil || w < 1 || w > 7 {
				return "", errors.New("недопустимый день недели (должен быть от 1 до 7)")
			}
			weekdays[w] = true
		}

		for {
			date = date.AddDate(0, 0, 1)
			if !afterNow(date, now) {
				continue
			}
			if weekdays[int(date.Weekday())] {
				break
			}
			if date.Weekday() == time.Sunday && weekdays[7] {
				break
			}
		}

	case "m":
		if len(parts) < 2 || len(parts) > 3 {
			return "", errors.New("неверный формат правила m")
		}
		daysStr := strings.Split(parts[1], ",")
		var days [32]bool
		var hasNegative bool
		for _, d := range daysStr {
			day, err := strconv.Atoi(d)
			if err != nil || day == 0 || day > 31 || day < -2 {
				return "", errors.New("недопустимый день месяца")
			}
			if day < 0 {
				hasNegative = true
			} else {
				days[day] = true
			}
		}

		var months [13]bool
		var hasMonths bool
		if len(parts) == 3 {
			hasMonths = true
			monthsStr := strings.Split(parts[2], ",")
			for _, m := range monthsStr {
				month, err := strconv.Atoi(m)
				if err != nil || month < 1 || month > 12 {
					return "", errors.New("недопустимый месяц (должен быть от 1 до 12)")
				}
				months[month] = true
			}
		}

		for {
			date = date.AddDate(0, 0, 1)
			if !afterNow(date, now) {
				continue
			}

			if hasMonths && !months[int(date.Month())] {
				continue
			}

			y, m, d := date.Date()
			lastDay := time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day()

			matched := days[d]
			if !matched && hasNegative {
				if daysStr[0] == "-1" && d == lastDay {
					matched = true
				}
				if daysStr[0] == "-2" && d == lastDay-1 {
					matched = true
				}
				for _, ds := range daysStr {
					if ds == "-1" && d == lastDay {
						matched = true
					}
					if ds == "-2" && d == lastDay-1 {
						matched = true
					}
				}
			}

			if matched {
				break
			}
		}

	default:
		return "", errors.New("неподдерживаемый формат правила повторения")
	}

	return date.Format(dateFormat), nil
}
