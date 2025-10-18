package api

import (
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"ExamprojectYA/pkg/db"
)

// NextDate возвращает следующую дату задачи после lastDone по правилу repeat
func NextDate(now time.Time, lastDone string, repeat string) (string, error) {
	if strings.TrimSpace(repeat) == "" {
		return "", nil // пустой repeat -> нет следующей даты
	}

	startDate, err := time.Parse(db.DateFormat, lastDone)
	if err != nil {
		return "", errors.New("неправильная дата lastDone")
	}

	sliced := strings.Fields(repeat)
	if len(sliced) == 0 {
		return "", errors.New("недопустимый формат repeat")
	}

	switch sliced[0] {
	case "d":
		if len(sliced) != 2 {
			return "", errors.New("не указан интервал в днях")
		}
		n, err := strconv.Atoi(sliced[1])
		if err != nil || n < 1 {
			return "", errors.New("недопустимое значение для дней")
		}
		if n <= 0 || n > 400 {
			return "", errors.New("интервал дней должен быть от 1 до 400")
		}

		next := startDate.AddDate(0, 0, n)
		for !next.After(now) {
			next = next.AddDate(0, 0, n)
		}
		return next.Format(db.DateFormat), nil

	case "y":
		next := startDate.AddDate(1, 0, 0)
		for !next.After(now) {
			next = next.AddDate(1, 0, 0)
		}
		// поправка для високосного 29 февраля
		if startDate.Month() == time.February && startDate.Day() == 29 {
			if !(next.Month() == time.February && next.Day() == 29) {
				next = time.Date(next.Year(), time.March, 1, 0, 0, 0, 0, next.Location())
			}
		}
		return next.Format(db.DateFormat), nil

	case "w":
		if len(sliced) != 2 {
			return "", errors.New("неверный формат для недельного повторения")
		}
		weekdaySet := map[time.Weekday]bool{}
		for _, s := range strings.Split(sliced[1], ",") {
			v, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil || v < 1 || v > 7 {
				return "", errors.New("недопустимое значение для w")
			}
			if v == 7 {
				weekdaySet[time.Sunday] = true
			} else {
				weekdaySet[time.Weekday(v)] = true
			}
		}

		next := startDate.AddDate(0, 0, 1)
		for i := 0; i < 366*10; i++ {
			if weekdaySet[next.Weekday()] && next.After(now) {
				return next.Format(db.DateFormat), nil
			}
			next = next.AddDate(0, 0, 1)
		}
		return "", nil

	case "m":
		if len(sliced) < 2 {
			return "", errors.New("неверный формат для месячного повторения")
		}

		days, err := parseDays(sliced[1])
		if err != nil {
			return "", err
		}
		sort.Ints(days)

		monthFilter := map[int]bool{}
		if len(sliced) >= 3 {
			monthFilter, err = parseMonths(sliced[2])
			if err != nil {
				return "", err
			}
		}

		year := startDate.Year()
		month := int(startDate.Month())

		for i := 0; i < 120; i++ {
			if len(monthFilter) > 0 && !monthFilter[month] {
				month++
				if month > 12 {
					month = 1
					year++
				}
				continue
			}

			lastDay := getLastDayOfMonth(year, time.Month(month))
			candidates := []time.Time{}

			for _, d := range days {
				var targetDay int
				switch d {
				case -1:
					targetDay = lastDay
				case -2:
					if lastDay < 2 {
						continue
					}
					targetDay = lastDay - 1
				default:
					if d > lastDay {
						continue
					}
					targetDay = d
				}

				candidate := time.Date(year, time.Month(month), targetDay, 0, 0, 0, 0, startDate.Location())
				if candidate.After(startDate) && candidate.After(now) {
					candidates = append(candidates, candidate)
				}
			}

			if len(candidates) > 0 {
				sort.Slice(candidates, func(i, j int) bool {
					return candidates[i].Before(candidates[j])
				})
				return candidates[0].Format(db.DateFormat), nil
			}

			month++
			if month > 12 {
				month = 1
				year++
			}
		}

		return "", nil

	default:
		return "", errors.New("неподдерживаемый формат repeat")
	}
}

func parseDays(raw string) ([]int, error) {
	parts := strings.Split(raw, ",")
	var days []int
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		v, err := strconv.Atoi(p)
		if err != nil || !((v >= 1 && v <= 31) || v == -1 || v == -2) {
			return nil, errors.New("недопустимый день месяца")
		}
		days = append(days, v)
	}
	if len(days) == 0 {
		return nil, errors.New("нет дней для повторения m")
	}
	return days, nil
}

func parseMonths(raw string) (map[int]bool, error) {
	parts := strings.Split(raw, ",")
	m := map[int]bool{}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		v, err := strconv.Atoi(p)
		if err != nil || v < 1 || v > 12 {
			return nil, errors.New("недопустимый месяц")
		}
		m[v] = true
	}
	return m, nil
}

func getLastDayOfMonth(year int, month time.Month) int {
	if month == time.December {
		return 31
	}
	firstNext := time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC)
	last := firstNext.AddDate(0, 0, -1)
	return last.Day()
}

// nextDayHandler — HTTP-обработчик API для получения следующей даты
func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	var err error

	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(db.DateFormat, nowStr)
		if err != nil {
			http.Error(w, "некорректная дата now", http.StatusBadRequest)
			return
		}
	}

	_, err = time.Parse(db.DateFormat, dateStr)
	if err != nil {
		http.Error(w, "некорректная дата date", http.StatusBadRequest)
		return
	}

	nextDate, err := NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(nextDate))
}
