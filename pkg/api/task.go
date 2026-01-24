package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ExamprojectYA/pkg/db"
)

// Вспомогательные функции

// Проверка корректности правила повторения
func isValidRepeatPattern(repeat string) bool {
	if repeat == "" {
		return true
	}

	switch repeat[0] {
	case 'd', 'y':
		parts := strings.SplitN(repeat, " ", 2)
		if len(parts) == 1 && repeat[0] == 'y' {
			return true // "y" без числа допустимо
		}
		if len(parts) != 2 {
			return false
		}
		_, err := strconv.Atoi(parts[1])
		return err == nil
	case 'w', 'm':
		parts := strings.SplitN(repeat, " ", 2)
		if len(parts) != 2 {
			return false
		}
		return true
	default:
		return false
	}
}

// writeJson отправляет данные в формате JSON
func writeJson(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// isValidDate проверяет корректность даты в формате YYYYMMDD
func isValidDate(date string) bool {
	if len(date) != 8 {
		return false
	}
	year, err1 := strconv.Atoi(date[:4])
	month, err2 := strconv.Atoi(date[4:6])
	day, err3 := strconv.Atoi(date[6:])
	if err1 != nil || err2 != nil || err3 != nil {
		return false
	}
	if month < 1 || month > 12 {
		return false
	}
	loc := time.Now().Location()
	firstOfMonth := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, loc)
	lastDay := firstOfMonth.AddDate(0, 1, -1).Day()
	return day >= 1 && day <= lastDay
}

// Handlers

// AddTaskHandler обрабатывает POST-запросы для добавления задачи
func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJson(w, map[string]string{"error": "Метод не поддерживается"}, http.StatusMethodNotAllowed)
		return
	}

	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, map[string]string{"error": "Ошибка десериализации JSON"}, http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Проверка обязательного поля title
	if task.Title == "" {
		writeJson(w, map[string]string{"error": "Не указан заголовок задачи"}, http.StatusBadRequest)
		return
	}

	now := time.Now()
	currentDate := now.Format(db.DateFormat)

	// Если дата пустая или "today", ставит текущую дату
	if task.Date == "" || task.Date == "today" {
		task.Date = currentDate
	}

	// Проверяет формат даты
	parsedDate, err := time.Parse(db.DateFormat, task.Date)
	if err != nil {
		writeJson(w, map[string]string{"error": "Дата представлена в неверном формате"}, http.StatusBadRequest)
		return
	}

	// Проверка корректности повторения
	if !isValidRepeatPattern(task.Repeat) {
		writeJson(w, map[string]string{"error": "Неверный формат правила повторения"}, http.StatusBadRequest)
		return
	}

	// Если дата меньше сегодняшней — заменяем на текущую
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if parsedDate.Before(todayStart) {
		task.Date = currentDate
	}

	// Добавляет задачу в БД
	id, err := db.AddTask(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": "Ошибка при добавлении задачи"}, http.StatusInternalServerError)
		return
	}

	writeJson(w, map[string]int64{"id": id}, http.StatusOK)
}

// GetTaskHandler возвращает задачу по ID
func GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJson(w, map[string]string{"error": "Задача не найдена"}, http.StatusNotFound)
		return
	}

	writeJson(w, task, http.StatusOK)
}

// UpdateTaskHandler обновляет задачу
func UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, map[string]string{"error": "Ошибка десериализации JSON"}, http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if task.Id == "" || task.Title == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор или заголовок задачи"}, http.StatusBadRequest)
		return
	}

	// Проверка корректности даты
	if !isValidDate(task.Date) {
		writeJson(w, map[string]string{"error": "Некорректная дата"}, http.StatusBadRequest)
		return
	}

	// Проверка, что дата не меньше сегодняшней
	today := time.Now().Format(db.DateFormat)
	if task.Date < today {
		writeJson(w, map[string]string{"error": "Дата не может быть меньше сегодняшней"}, http.StatusBadRequest)
		return
	}

	// Проверка корректности repeat
	if !isValidRepeatPattern(task.Repeat) {
		writeJson(w, map[string]string{"error": "Неверный формат правила повторения"}, http.StatusBadRequest)
		return
	}

	// Обновляет задачу в БД
	if err := db.UpdateTask(&task); err != nil {
		writeJson(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	writeJson(w, map[string]interface{}{}, http.StatusOK)
}

// DeleteTaskHandler удаляет задачу
func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeJson(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	writeJson(w, map[string]interface{}{}, http.StatusOK)
}

// DoneTaskHandler отмечает задачу как выполненную
func DoneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJson(w, map[string]string{"error": "Задача не найдена"}, http.StatusNotFound)
		return
	}

	// Если задача не повторяется — просто удаляем
	if strings.TrimSpace(task.Repeat) == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJson(w, map[string]string{"error": "Ошибка при удалении задачи"}, http.StatusInternalServerError)
			return
		}
		writeJson(w, map[string]string{}, http.StatusOK)
		return
	}

	// Используем текущую дату для вычисления следующей даты
	now := time.Now()
	nextDate, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeJson(w, map[string]string{"error": "Ошибка при вычислении следующей даты: " + err.Error()}, http.StatusBadRequest)
		return
	}

	// Обновляем дату в БД
	if err := db.UpdateTaskDate(id, nextDate); err != nil {
		writeJson(w, map[string]string{"error": "Ошибка при обновлении даты"}, http.StatusInternalServerError)
		return
	}

	writeJson(w, map[string]string{}, http.StatusOK)
}
