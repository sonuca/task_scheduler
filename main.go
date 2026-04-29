package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"task_scheduler/pkg"
)

const defaultPort = "7540"

// main запускает инициализацию БД, маршруты и HTTP-сервер.
func main() {
	db, err := pkg.InitDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = defaultPort
	}

	webDir := resolveWebDir()
	http.HandleFunc("/api/signin", pkg.SigninHandler)
	http.HandleFunc("/api/task", pkg.Auth(pkg.TaskHandler))
	http.HandleFunc("/api/task/done", pkg.Auth(pkg.TaskDoneHandler))
	http.HandleFunc("/api/tasks", pkg.Auth(pkg.TasksHandler))
	http.HandleFunc("/api/nextdate", pkg.NextDateHandler)
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

// resolveWebDir ищет каталог web рядом с main.go.
func resolveWebDir() string {
	if _, filename, _, ok := runtime.Caller(0); ok {
		path := filepath.Join(filepath.Dir(filename), "web")
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			return path
		}
	}
	return "./web"
}
