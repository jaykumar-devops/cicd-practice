package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func Add(a, b int) int {
	return a + b
}

type Note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

var notesCreated = promauto.NewCounter(prometheus.CounterOpts{
	Name: "notes_created_total",
	Help: "Number of notes created through the API.",
})

func connectDB() *sql.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	for i := 1; i <= 30; i++ {
		if err = db.Ping(); err == nil {
			return db
		}
		log.Printf("database not ready (try %d of 30): %v", i, err)
		time.Sleep(2 * time.Second)
	}
	log.Fatal("could not connect to the database")
	return nil
}

func main() {
	db := connectDB()
	defer func() { _ = db.Close() }()

	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS notes (
		id serial PRIMARY KEY,
		text varchar(100)
	)`)
	if err != nil {
		log.Fatal(err)
	}

	http.Handle("/metrics", promhttp.Handler())

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintln(w, "Hello from CD v3, 2+3 =", Add(2, 3))
	})

	http.HandleFunc("/notes", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			rows, err := db.Query("SELECT id, COALESCE(text, '') FROM notes ORDER BY id")
			if err != nil {
				http.Error(w, "database error", http.StatusInternalServerError)
				return
			}
			defer func() { _ = rows.Close() }()
			notes := []Note{}
			for rows.Next() {
				var n Note
				if err := rows.Scan(&n.ID, &n.Text); err != nil {
					http.Error(w, "database error", http.StatusInternalServerError)
					return
				}
				notes = append(notes, n)
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(notes)

		case http.MethodPost:
			text := strings.TrimSpace(r.FormValue("text"))
			if text == "" || len(text) > 100 {
				http.Error(w, "text must be 1 to 100 characters", http.StatusBadRequest)
				return
			}
			if _, err := db.Exec("INSERT INTO notes (text) VALUES ($1)", text); err != nil {
				http.Error(w, "database error", http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
			notesCreated.Inc()
			_, _ = fmt.Fprintln(w, "saved")

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
