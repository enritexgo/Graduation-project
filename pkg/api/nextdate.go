package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// NextDateHandler обрабатывает запросы на получение следующей даты
func NextDateHandler(w http.ResponseWriter, r *http.Request) {

	var (
		now  time.Time
		err  error
		date string
	)

	nowStr := r.URL.Query().Get("now")
	dateStr := r.URL.Query().Get("date")
	repeatStr := r.URL.Query().Get("repeat")

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if now, err = time.Parse(dateLayout, nowStr); err != nil {
		http.Error(w, "invalid now format", http.StatusBadRequest)
		w.Write([]byte(""))
		return
	}

	if now.Equal((time.Time{})) || dateStr == "" || repeatStr == "" {
		http.Error(w, "invalid input parameters", http.StatusBadRequest)
		w.Write([]byte(""))
		return
	} else if date, err = NextDate(now, dateStr, repeatStr); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		w.Write([]byte(""))
		return
	}

	w.Write([]byte(date))

}

// NextDate возвращает следующую дату в формате YYYYMMDD
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	var (
		date time.Time
		err  error
	)

	if repeat == "" {
		return "", errors.New("empty repeating rule")
	}

	if date, err = time.Parse(dateLayout, dstart); err != nil {
		return "", fmt.Errorf("invalid date format: %w", err)
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("invalid repeating rule format")
	}

	switch parts[0] {
	case "d":
		if len(parts) < 2 {
			return "", errors.New("invalid day count")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days < 1 || days > 400 {
			return "", fmt.Errorf("invalid day count: %s", parts[1])
		}

		for {
			date = date.AddDate(0, 0, days)
			if date.After(now) {
				break
			}
		}
	case "y":
		for {
			date = date.AddDate(1, 0, 0)
			if date.After(now) {
				break
			}
		}
	default:
		return "", fmt.Errorf("invalid repeat rule: %s", parts[0])
	}

	return formDL(date), nil
}
