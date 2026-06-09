package main

import (
	"log"
	"net/http"

	"example.com/pz15-vps/internal/config"
	httpapi "example.com/pz15-vps/internal/httpapi"
	"example.com/pz15-vps/internal/service"
	"example.com/pz15-vps/internal/task"
)

func main() {
	cfg := config.Load()

	repo := task.NewRepo()
	taskService := service.NewTaskService(repo)
	handler := httpapi.NewHandler(taskService)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", httpapi.Health)
	mux.HandleFunc("/v1/tasks", handler.Tasks)
	mux.HandleFunc("/v1/tasks/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handler.GetTaskByID(w, r)
		case http.MethodPatch:
			handler.PatchTask(w, r)
		case http.MethodDelete:
			handler.DeleteTask(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	addr := ":" + cfg.Port
	log.Printf("tasks service v%s starting on %s log_level=%s", httpapi.Version, addr, cfg.LogLevel)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
