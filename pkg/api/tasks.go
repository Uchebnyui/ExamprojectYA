package api

import (
	"encoding/json"
	"net/http"
	"time"

	"ExamprojectYA/pkg/db"
)

// TasksResp структура для ответа с задачами
type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// Константа лимита задач
const TasksLimit = 30

// tasksHandler обрабатывает GET-запросы для /api/tasks
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	search := r.URL.Query().Get("search")

	var (
		tasks []*db.Task
		err   error
	)

	// Проверяем, указана ли строка поиска
	if search != "" {
		// Проверяем, является ли search датой в формате 02.01.2006
		if parsedDate, errParse := time.Parse("02.01.2006", search); errParse == nil {
			// Преобразуем к формату БД: 20060102
			dbDate := parsedDate.Format(db.DateFormat)
			tasks, err = db.TasksByDate(dbDate, TasksLimit)
		} else {
			tasks, err = db.TasksBySearch(search, TasksLimit)
		}
	} else {
		// Без параметров — вернуть все задачи
		tasks, err = db.Tasks(TasksLimit)
	}

	if err != nil {
		http.Error(w, `{"error":"Ошибка при получении задач"}`, http.StatusInternalServerError)
		return
	}

	if tasks == nil {
		tasks = []*db.Task{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(TasksResp{Tasks: tasks})
}
