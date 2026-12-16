package api

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"go_final_project/pkg/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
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

	writeJson(w, http.StatusOK, task)
}
