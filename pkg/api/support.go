// support.go - вспомогательные функции
package api

import (
	"encoding/json"
	"net/http"
	"time"
)

const dateLayout string = "20060102"

// AfterNow проверяет, что дата не в прошлом
func afterNow(now, date time.Time) bool {
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())

	return date.Before(now)
}

// formDL преобразует время в строку формата YYYYMMDD
func formDL(t time.Time) string {
	return t.Format(dateLayout)
}

// WriteJson взаимодействует с клентом для отправки ответа в формате json и возвращает ошибку при необходимости
func writeJson(w http.ResponseWriter, data any) error {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	return json.NewEncoder(w).Encode(data)
}
