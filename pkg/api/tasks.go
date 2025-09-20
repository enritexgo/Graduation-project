package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"Graduation-project/pkg/db"
)

// TasksResp — структура ответа с задачами
type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// TasksHandler - обработчик для получения списка задач
func TasksHandler(w http.ResponseWriter, r *http.Request) {

	query := r.URL.Query().Get("search")
	lim := 50
	tasks, err := db.Tasks(lim, query)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	if tasks == nil {
		tasks = []*db.Task{}
	}

	writeJson(w, TasksResp{Tasks: tasks})
}

// addTaskHandler добавляет задачу в БД
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var t db.Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		writeJson(w, map[string]error{"error": fmt.Errorf("invalid decoding: %w", err)})
		return
	}

	if t.Title == "" {
		w.WriteHeader(http.StatusBadRequest)
		writeJson(w, map[string]string{"error": "title's field is empty"})
		return
	}

	now := time.Now()
	nowDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if t.Date == "" {
		t.Date = formDL(nowDate)
	} else {
		parsedDate, err := time.Parse(dateLayout, t.Date)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			writeJson(w, map[string]error{"error": fmt.Errorf("invalid parsing date: %w", err)})
			return
		}

		if afterNow(nowDate, parsedDate) {
			if t.Repeat == "" {
				t.Date = formDL(nowDate)
			} else {
				nextDate, err := NextDate(now, t.Date, t.Repeat)
				if err != nil {
					w.WriteHeader(http.StatusBadRequest)
					writeJson(w, map[string]error{"error": fmt.Errorf("invalid using NextDate() in addTsakHandler: %w", err)})
					return
				}
				t.Date = nextDate
			}
		}
	}
	id, err := db.AddTask(&t)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		writeJson(w, map[string]error{"error": fmt.Errorf("adding an issue: %w", err)})
		return
	}

	writeJson(w, map[string]string{"id": fmt.Sprint(id)})
}

// getTaskHandler - обработчик для получения задачи по id
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		writeJson(w, map[string]string{"error": "invalid input parameters"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		writeJson(w, map[string]error{"error": fmt.Errorf("invalid using GetTask() in getTaskHandler: %w", err)})
		return
	}

	writeJson(w, task)
}

// putTaskHandler - обработчик для добавления задачи
func putTaskHandler(w http.ResponseWriter, r *http.Request) {
	var (
		t   db.Task
		err error
	)

	if err = json.NewDecoder(r.Body).Decode(&t); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		writeJson(w, map[string]error{"error": fmt.Errorf("invalid decode in putTaskHandler: %w", err)})
		return
	}

	if t.ID == "" || t.Title == "" {
		w.WriteHeader(http.StatusBadRequest)
		writeJson(w, map[string]string{"error": "invalid input parameters"})
		return
	}

	now := time.Now()
	nowDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if t.Date == "" {
		t.Date = formDL(nowDate)
	} else {
		parsedDate, err := time.Parse(dateLayout, t.Date)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			writeJson(w, map[string]error{"error": fmt.Errorf("invalid date format: %w", err)})
			return
		}

		if afterNow(nowDate, parsedDate) {
			if t.Repeat == "" {
				t.Date = formDL(nowDate)
			} else {
				nextDate, err := NextDate(now, t.Date, t.Repeat)
				if err != nil {
					w.WriteHeader(http.StatusBadRequest)
					writeJson(w, map[string]error{"error": fmt.Errorf("invalid using NextDate() in putTsakHandler: %w", err)})
					return
				}
				t.Date = nextDate
			}
		}
	}

	if err = db.UpdateTask(&t); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		writeJson(w, map[string]error{"error": fmt.Errorf("invalid using UpdateTask() in putTaskHandler: %w", err)})
		return
	}

	writeJson(w, map[string]string{})
}

// deleteTaskHandler - обработчик для удаления задачи
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		writeJson(w, map[string]string{"error": "invalid input parameters"})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		writeJson(w, map[string]error{"error": fmt.Errorf("invalid using DeleteTask() in deleteTaskHandler: %w", err)})
		return
	}

	writeJson(w, map[string]string{})
}

// taskDoneHandler - обработчик для завершения задачи
func taskDoneHandler(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		writeJson(w, map[string]string{"error": "invalid input parameters"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		writeJson(w, map[string]error{"error": fmt.Errorf("invalid using GetTask in taskDoneHandler: %w", err)})
		return
	}

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			writeJson(w, map[string]error{"error": fmt.Errorf("invalid using DeleteTask in taskDoneHandler: %w", err)})
			return
		}
	} else {
		nextDate, err := NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			writeJson(w, map[string]error{"error": fmt.Errorf("invalid using NextDate in taskDoneHandler: %w", err)})
			return
		}

		if err = db.UpdateDate(id, nextDate); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			writeJson(w, map[string]error{"error": fmt.Errorf("invalid using UpdateDate in taskDoneHandler: %w", err)})
			return
		}
	}

	writeJson(w, map[string]string{})
}
