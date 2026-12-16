package api

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"go_final_project/pkg/db"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeJson(w, http.StatusMethodNotAllowed, map[string]string{"error": "метод не поддерживается"})
		return
	}

	id := r.FormValue("id")
	if id == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		if errors.Is(err, db.ErrInvalidID) {
			writeJson(w, http.StatusBadRequest, map[string]string{"error": "Некорректный идентификатор"})
			return
		}
		if errors.Is(err, sql.ErrNoRows) {
			writeJson(w, http.StatusNotFound, map[string]string{"error": "Задача не найдена"})
			return
		}
		log.Printf("ошибка удаления задачи из БД: %v", err)
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Внутренняя ошибка"})
		return
	}

	writeJson(w, http.StatusOK, map[string]string{})
}
