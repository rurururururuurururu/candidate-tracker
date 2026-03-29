package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)


type User struct {
	ID   int    `db:"id"   json:"id"`
	Name string `db:"name" json:"name"`
	Role string `db:"role" json:"role"`
}

type Candidate struct {
	ID        int        `db:"id"         json:"id"`
	FullName  string     `db:"full_name"  json:"full_name"`
	Position  string     `db:"position"   json:"position"`
	Email     string     `db:"email"      json:"email"`
	Phone     string     `db:"phone"      json:"phone"`
	Status    string     `db:"status"     json:"status"`
	CreatedBy int        `db:"created_by" json:"created_by"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt time.Time  `db:"updated_at" json:"updated_at"`
}

type Comment struct {
	ID          int       `db:"id"           json:"id"`
	CandidateID int       `db:"candidate_id" json:"candidate_id"`
	UserID      int       `db:"user_id"      json:"user_id"`
	UserName    string    `db:"user_name"    json:"user_name"`
	Text        string    `db:"text"         json:"text"`
	CreatedAt   time.Time `db:"created_at"   json:"created_at"`
}


var statusOrder = []string{"new", "interview", "offer", "hired", "rejected"}

func statusIndex(s string) int {
	for i, v := range statusOrder {
		if v == s { return i }
	}
	return -1
}

func isValidTransition(from, to string) bool {
	if to == "rejected" { return true }
	fi := statusIndex(from)
	ti := statusIndex(to)
	if fi < 0 || ti < 0 { return false }
	diff := ti - fi
	return diff == 1 || diff == -1
}


var db *sqlx.DB

func initDB() {
	var err error
	dsn := "user=user password=password dbname=candidate_db sslmode=disable host=db port=5432"
	for i := 0; i < 10; i++ {
		db, err = sqlx.Connect("postgres", dsn)
		if err == nil { break }
		log.Printf("Ожидание БД... попытка %d/10", i+1)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalln("Не удалось подключиться к БД:", err)
	}

	migrationSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id   SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		role TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS candidates (
		id         SERIAL PRIMARY KEY,
		full_name  TEXT NOT NULL,
		position   TEXT NOT NULL,
		email      TEXT UNIQUE NOT NULL,
		phone      TEXT DEFAULT '',
		status     TEXT NOT NULL DEFAULT 'new',
		created_by INTEGER REFERENCES users(id),
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS candidate_comments (
		id           SERIAL PRIMARY KEY,
		candidate_id INTEGER NOT NULL REFERENCES candidates(id) ON DELETE CASCADE,
		user_id      INTEGER NOT NULL REFERENCES users(id),
		text         TEXT NOT NULL,
		created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_candidates_status_position ON candidates(status, position, created_at);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_candidates_email ON candidates(email);
	CREATE INDEX IF NOT EXISTS idx_comments_candidate ON candidate_comments(candidate_id, created_at);
	`
	db.MustExec(migrationSQL)

	var count int
	db.Get(&count, "SELECT count(*) FROM users")
	if count == 0 {
		db.MustExec(`
			INSERT INTO users (name, role) VALUES
			('Администратор', 'admin'),
			('HR-Менеджер', 'hr'),
			('Техлид', 'manager')
		`)
		log.Println("Начальные пользователи созданы")
	}
	log.Println("БД готова")
}


func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func currentUser(r *http.Request) (*User, error) {
	idStr := r.Header.Get("X-User-Id")
	if idStr == "" { return nil, nil }
	id, err := strconv.Atoi(idStr)
	if err != nil { return nil, err }
	var u User
	err = db.Get(&u, "SELECT * FROM users WHERE id=$1", id)
	if err != nil { return nil, err }
	return &u, nil
}


func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.RequestURI)
		next.ServeHTTP(w, r)
	})
}


func getUsers(w http.ResponseWriter, r *http.Request) {
	var users []User
	db.Select(&users, "SELECT * FROM users ORDER BY id")
	writeJSON(w, 200, users)
}

func getCandidates(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	status   := q.Get("status")
	position := q.Get("position")
	search   := q.Get("search")

	query := "SELECT * FROM candidates WHERE 1=1"
	args  := []interface{}{}
	i     := 1

	if status != "" {
		query += " AND status=$" + strconv.Itoa(i); args = append(args, status); i++
	}
	if position != "" {
		query += " AND position ILIKE $" + strconv.Itoa(i); args = append(args, "%"+position+"%"); i++
	}
	if search != "" {
		query += " AND (full_name ILIKE $" + strconv.Itoa(i) + " OR email ILIKE $" + strconv.Itoa(i) + ")"
		args = append(args, "%"+search+"%"); i++
	}
	query += " ORDER BY id DESC"

	var list []Candidate
	err := db.Select(&list, query, args...)
	if err != nil {
		list = []Candidate{}
	}
	writeJSON(w, 200, list)
}

func createCandidate(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r)
	if user == nil || (user.Role != "hr" && user.Role != "admin") {
		writeError(w, 403, "Нет доступа")
		return
	}

	var c Candidate
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		writeError(w, 400, "Неверный JSON")
		return
	}
	if strings.TrimSpace(c.FullName) == "" || strings.TrimSpace(c.Position) == "" || strings.TrimSpace(c.Email) == "" {
		writeError(w, 400, "Обязательные поля: full_name, position, email")
		return
	}
	if !strings.Contains(c.Email, "@") {
		writeError(w, 400, "Некорректный email")
		return
	}

	c.Status = "new"
	c.CreatedBy = user.ID

	var id int
	err := db.QueryRow(`
		INSERT INTO candidates (full_name, position, email, phone, status, created_by)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		c.FullName, c.Position, c.Email, c.Phone, c.Status, c.CreatedBy,
	).Scan(&id)
	if err != nil {
		writeError(w, 409, "Email уже занят")
		return
	}
	writeJSON(w, 201, map[string]int{"id": id})
}

func getCandidate(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var c Candidate
	if err := db.Get(&c, "SELECT * FROM candidates WHERE id=$1", id); err != nil {
		writeError(w, 404, "Кандидат не найден")
		return
	}
	writeJSON(w, 200, c)
}

func updateCandidate(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r)
	if user == nil {
		writeError(w, 401, "Требуется авторизация")
		return
	}

	id := mux.Vars(r)["id"]
	var existing Candidate
	if err := db.Get(&existing, "SELECT * FROM candidates WHERE id=$1", id); err != nil {
		writeError(w, 404, "Кандидат не найден")
		return
	}

	var input map[string]interface{}
	json.NewDecoder(r.Body).Decode(&input)

	if newStatus, ok := input["status"].(string); ok && newStatus != existing.Status {
		if !isValidTransition(existing.Status, newStatus) {
			writeError(w, 400, "Недопустимый переход статуса")
			return
		}
		existing.Status = newStatus
	}

	if user.Role == "hr" || user.Role == "admin" {
		if v, ok := input["full_name"].(string); ok && v != "" { existing.FullName = v }
		if v, ok := input["position"].(string); ok && v != "" { existing.Position = v }
		if v, ok := input["phone"].(string); ok { existing.Phone = v }
	}

	_, err := db.Exec(`
		UPDATE candidates SET full_name=$1, position=$2, phone=$3, status=$4, updated_at=NOW()
		WHERE id=$5`,
		existing.FullName, existing.Position, existing.Phone, existing.Status, id,
	)
	if err != nil {
		writeError(w, 500, "Ошибка обновления")
		return
	}
	writeJSON(w, 200, existing)
}

func deleteCandidate(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r)
	if user == nil || user.Role != "admin" {
		writeError(w, 403, "Только admin может удалять кандидатов")
		return
	}
	id := mux.Vars(r)["id"]
	db.Exec("DELETE FROM candidates WHERE id=$1", id)
	w.WriteHeader(204)
}

func addComment(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r)
	if user == nil {
		writeError(w, 401, "Требуется авторизация")
		return
	}

	id := mux.Vars(r)["id"]
	var input struct {
		Text string `json:"text"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	if strings.TrimSpace(input.Text) == "" {
		writeError(w, 400, "Текст комментария обязателен")
		return
	}

	var commentID int
	err := db.QueryRow(`
		INSERT INTO candidate_comments (candidate_id, user_id, text)
		VALUES ($1, $2, $3) RETURNING id`,
		id, user.ID, input.Text,
	).Scan(&commentID)
	if err != nil {
		writeError(w, 500, "Ошибка добавления комментария")
		return
	}
	writeJSON(w, 201, map[string]int{"id": commentID})
}

func getComments(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var comments []Comment
	err := db.Select(&comments, `
		SELECT cc.id, cc.candidate_id, cc.user_id, u.name AS user_name, cc.text, cc.created_at
		FROM candidate_comments cc
		JOIN users u ON u.id = cc.user_id
		WHERE cc.candidate_id=$1
		ORDER BY cc.created_at ASC`, id)
	if err != nil { comments = []Comment{} }
	writeJSON(w, 200, comments)
}

func deleteComment(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r)
	if user == nil {
		writeError(w, 401, "Требуется авторизация")
		return
	}

	id := mux.Vars(r)["id"]
	var c Comment
	if err := db.Get(&c, "SELECT * FROM candidate_comments WHERE id=$1", id); err != nil {
		writeError(w, 404, "Комментарий не найден")
		return
	}

	if user.Role != "admin" && user.ID != c.UserID {
		writeError(w, 403, "Нет доступа")
		return
	}

	db.Exec("DELETE FROM candidate_comments WHERE id=$1", id)
	w.WriteHeader(204)
}


func main() {
	initDB()

	r := mux.NewRouter()
	r.Use(loggingMiddleware)

	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/users", getUsers).Methods("GET")
	api.HandleFunc("/candidates", getCandidates).Methods("GET")
	api.HandleFunc("/candidates", createCandidate).Methods("POST")
	api.HandleFunc("/candidates/{id}", getCandidate).Methods("GET")
	api.HandleFunc("/candidates/{id}", updateCandidate).Methods("PUT")
	api.HandleFunc("/candidates/{id}", deleteCandidate).Methods("DELETE")
	api.HandleFunc("/candidates/{id}/comments", getComments).Methods("GET")
	api.HandleFunc("/candidates/{id}/comments", addComment).Methods("POST")
	api.HandleFunc("/candidate-comments/{id}", deleteComment).Methods("DELETE")

	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./static/")))

	log.Println("Сервер запущен: http://localhost:8080")
	http.ListenAndServe(":8080", r)
}
