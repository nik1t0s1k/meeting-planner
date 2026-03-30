package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"github.com/jmoiron/sqlx"

	"meeting-planner/internal/handler"
	"meeting-planner/internal/repository"
	"meeting-planner/internal/service"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN is not set")
	}

	var db *sqlx.DB
	var err error
	for i := 0; i < 10; i++ {
		db, err = sqlx.Connect("postgres", dsn)
		if err == nil {
			break
		}
		log.Println("Postgres не готов, ждем 3 секунды...")
		time.Sleep(3 * time.Second)
	}
	if err != nil {
		log.Fatal("Failed to connect to DB:", err)
	}
	log.Println("Connected to DB")

	userRepo := repository.NewUserRepo(db)
	meetingRepo := repository.NewMeetingRepo(db)
	topicRepo := repository.NewTopicRepo(db)

	userService := service.NewUserService(userRepo)
	meetingService := service.NewMeetingService(meetingRepo)
	topicService := service.NewTopicService(topicRepo)

	userHandler := handler.NewUserHandler(userService)
	meetingHandler := handler.NewMeetingHandler(meetingService)
	topicHandler := handler.NewTopicHandler(topicService)

	mux := http.NewServeMux()

	// API
	mux.HandleFunc("GET /users", userHandler.GetUsers)
	mux.HandleFunc("POST /meetings", meetingHandler.CreateMeeting)
	mux.HandleFunc("GET /meetings", meetingHandler.GetMeetings)
	mux.HandleFunc("GET /meetings/{id}", meetingHandler.GetMeetingByID)
	mux.HandleFunc("PUT /meetings/{id}", meetingHandler.UpdateMeeting)
	mux.HandleFunc("POST /topics/add", topicHandler.AddTopic)
	mux.HandleFunc("GET /topics", topicHandler.GetTopics)
	mux.HandleFunc("POST /topics/approve", topicHandler.ApproveTopic)
	mux.HandleFunc("POST /topics/reject", topicHandler.RejectTopic)
	mux.HandleFunc("PUT /topics/update", topicHandler.UpdateOrder)
	mux.HandleFunc("DELETE /topics/delete", topicHandler.DeleteTopic)

	// Статика: отдаём index.html для всех не-API и не-статических запросов
	fileServer := http.FileServer(http.Dir("./frontend"))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Если запрос к API (уже обработан выше) - не сюда
		// Проверяем, есть ли точка в пути - вероятно, запрос файла
		if strings.Contains(r.URL.Path, ".") {
			fileServer.ServeHTTP(w, r)
			return
		}
		// Иначе отдаём index.html (SPA)
		http.ServeFile(w, r, "./frontend/index.html")
	})

	log.Println("Server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}