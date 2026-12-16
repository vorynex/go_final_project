package server

import (
	"fmt"
	"net/http"
	"os"

	"go_final_project/pkg/api"
)

const defaultPort = "7540"

func Start() error {
	port := defaultPort
	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		port = envPort
	}

	api.Init()

	http.Handle("/", http.FileServer(http.Dir("web")))

	fmt.Printf("Сервер запущен: http://localhost:%s\n", port)
	return http.ListenAndServe(":"+port, nil)
}
