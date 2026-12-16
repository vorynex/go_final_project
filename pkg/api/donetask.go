package api

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"

	"go_final_project/pkg/db"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJson(w, http.StatusMethodNotAllowed, map[string]string{"error": "метод не поддерживается"})
		return
	}

	id := r.FormValue("id")
	if id == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		if errors.Is(err, db.ErrInvalidID) {
			writeJson(w, http.StatusBadRequest, map[string]string{"error": "Некорректный идентификатор"})
			return
		}
		if errors.Is(err, sql.ErrNoRows) {
			writeJson(w, http.StatusNotFound, map[string]string{"error": "Задача не найдена"})
			return
		}
		log.Printf("ошибка получения задачи из БД: %v", err)
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Внутренняя ошибка"})
		return
	}

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeJson(w, http.StatusNotFound, map[string]string{"error": "Задача не найдена"})
				return
			}
			log.Printf("ошибка удаления задачи из БД: %v", err)
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Внутренняя ошибка"})
			return
		}
	} else {
		nextDate, err := NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			writeJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if err := db.UpdateDate(nextDate, id); err != nil {
			if errors.Is(err, db.ErrInvalidID) {
				writeJson(w, http.StatusBadRequest, map[string]string{"error": "Некорректный идентификатор"})
				return
			}
			if errors.Is(err, sql.ErrNoRows) {
				writeJson(w, http.StatusNotFound, map[string]string{"error": "Задача не найдена"})
				return
			}
			log.Printf("ошибка обновления даты задачи в БД: %v", err)
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Внутренняя ошибка"})
			return
		}
	}

	writeJson(w, http.StatusOK, map[string]string{})
}
