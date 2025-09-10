package main

import (
	"database/sql"
	"log"
	"net/http"
	"task_manager_enhanced/handlers"
	"task_manager_enhanced/middleware"
	"task_manager_enhanced/utils"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

var DB *sql.DB
var JwtSecret []byte
var JwtExpiryHours int

func main() {
	port := utils.Getenv("PORT", "8080")
	dsn := utils.Getenv("DATABASE_URL", "")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}

	JwtSecret = []byte(utils.Getenv("JWT_SECRET", "secret"))
	JwtExpiryHours = utils.Atoi(utils.Getenv("JWT_EXP_HOURS", "72"))

	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	DB.SetConnMaxLifetime(5 * time.Minute)
	DB.SetMaxOpenConns(10)
	if err := DB.Ping(); err != nil {
		log.Fatalf("db ping: %v", err)
	}
	log.Println("Connected to DB")

	r := mux.NewRouter()

	
	r.HandleFunc("/api/register", handlers.RegisterHandler(DB)).Methods("POST")
	r.HandleFunc("/api/login", handlers.LoginHandler(DB, JwtSecret, JwtExpiryHours)).Methods("POST")

	
	api := r.PathPrefix("/api").Subrouter()
	api.Use(middleware.AuthMiddleware(JwtSecret))

	api.HandleFunc("/tasks", handlers.CreateTaskHandler(DB)).Methods("POST")
	api.HandleFunc("/tasks", handlers.ListTasksHandler(DB)).Methods("GET")
	api.HandleFunc("/tasks/{id:[0-9]+}", handlers.GetTaskHandler(DB)).Methods("GET")
	api.HandleFunc("/tasks/{id:[0-9]+}", handlers.UpdateTaskHandler(DB)).Methods("PUT")
	api.HandleFunc("/tasks/{id:[0-9]+}", handlers.DeleteTaskHandler(DB)).Methods("DELETE")
	api.HandleFunc("/admin/tasks", handlers.AdminListAllTasksHandler(DB)).Methods("GET")

	log.Printf("Listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system environment variables")
	}
}
