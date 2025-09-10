package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"task_manager_enhanced/models"
	"time"

	"github.com/gorilla/mux"
)

type taskReq struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

// Create Task
func CreateTaskHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value("user_id").(int)

		var req taskReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		if req.Title == "" {
			http.Error(w, "title required", http.StatusBadRequest)
			return
		}

		var id int
		err := db.QueryRow(
			`INSERT INTO tasks (user_id, title, description, status, updated_at)
             VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			userID, req.Title, req.Description, req.Status, time.Now(),
		).Scan(&id)
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]any{"id": id, "title": req.Title, "status": req.Status})
	}
}

// List tasks (only user’s tasks)
func ListTasksHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value("user_id").(int)

		rows, err := db.Query(`SELECT id, title, description, status, created_at, updated_at
                               FROM tasks WHERE user_id=$1 ORDER BY id`, userID)
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		tasks := []map[string]any{}
		for rows.Next() {
			var id int
			var title, desc, status string
			var createdAt, updatedAt time.Time
			rows.Scan(&id, &title, &desc, &status, &createdAt, &updatedAt)

			tasks = append(tasks, map[string]any{
				"id": id, "title": title, "description": desc,
				"status": status, "created_at": createdAt, "updated_at": updatedAt,
			})
		}

		json.NewEncoder(w).Encode(tasks)
	}
}

// Get single task
func GetTaskHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value("user_id").(int)
		id, _ := strconv.Atoi(mux.Vars(r)["id"])

		var title, desc, status string
		var createdAt, updatedAt time.Time
		err := db.QueryRow(
			`SELECT title, description, status, created_at, updated_at
             FROM tasks WHERE id=$1 AND user_id=$2`,
			id, userID,
		).Scan(&title, &desc, &status, &createdAt, &updatedAt)
		if err == sql.ErrNoRows {
			http.Error(w, "not found", http.StatusNotFound)
			return
		} else if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(map[string]any{
			"id": id, "title": title, "description": desc,
			"status": status, "created_at": createdAt, "updated_at": updatedAt,
		})
	}
}

// Update task
func UpdateTaskHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value("user_id").(int)
		id, _ := strconv.Atoi(mux.Vars(r)["id"])

		var req taskReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}

		res, err := db.Exec(
			`UPDATE tasks SET title=$1, description=$2, status=$3, updated_at=$4
             WHERE id=$5 AND user_id=$6`,
			req.Title, req.Description, req.Status, time.Now(), id, userID,
		)
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		rows, _ := res.RowsAffected()
		if rows == 0 {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		json.NewEncoder(w).Encode(map[string]any{"id": id, "updated": true})
	}
}

// Delete task
func DeleteTaskHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value("user_id").(int)
		id, _ := strconv.Atoi(mux.Vars(r)["id"])

		res, err := db.Exec(`DELETE FROM tasks WHERE id=$1 AND user_id=$2`, id, userID)
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		rows, _ := res.RowsAffected()
		if rows == 0 {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		json.NewEncoder(w).Encode(map[string]any{"id": id, "deleted": true})
	}
}

// Admin-only: list all tasks
func AdminListAllTasksHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Context().Value("role").(string)
		if role != "admin" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		rows, err := db.Query(`SELECT id, user_id, title, description, status, created_at, updated_at FROM tasks`)
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		tasks := []map[string]any{}
		for rows.Next() {
			var id, userID int
			var title, desc, status string
			var createdAt, updatedAt time.Time
			rows.Scan(&id, &userID, &title, &desc, &status, &createdAt, &updatedAt)

			tasks = append(tasks, map[string]any{
				"id": id, "user_id": userID, "title": title, "description": desc,
				"status": status, "created_at": createdAt, "updated_at": updatedAt,
			})
		}

		json.NewEncoder(w).Encode(tasks)
	}
}

func GetTasks(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value("userID").(int)

		status := r.URL.Query().Get("status")
		search := r.URL.Query().Get("search")

		query := "SELECT id, title, description, status FROM tasks WHERE user_id=$1"
		args := []interface{}{userID}
		i := 2

		if status != "" {
			query += " AND status=$" + strconv.Itoa(i)
			args = append(args, status)
			i++
		}

		if search != "" {
			query += " AND (title ILIKE $" + strconv.Itoa(i) + " OR description ILIKE $" + strconv.Itoa(i) + ")"
			args = append(args, "%"+search+"%")
		}

		rows, err := db.Query(query, args...)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var tasks []models.Task
		for rows.Next() {
			var t models.Task
			rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status)
			tasks = append(tasks, t)
		}

		json.NewEncoder(w).Encode(tasks)
	}
}
