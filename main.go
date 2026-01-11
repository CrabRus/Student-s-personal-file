package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

type Subject struct {
	ID    int
	Name  string
	Grade int
	Notes string
}

var subjects = []Subject{
	{ID: 1, Name: "Математика", Grade: 10, Notes: "Складний предмет, потрібно більше практики з інтегралами"},
	{ID: 2, Name: "Фізика", Grade: 8, Notes: "Багато формул"},
	{ID: 3, Name: "Програмування", Grade: 12, Notes: "Найцікавіший предмет"},
}

var nextID = len(subjects)

// GET /
func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if r.Method != http.MethodGet {
		http.Error(w, "❌ Дозволено тільки GET", http.StatusMethodNotAllowed)
		return
	}

	fmt.Fprintln(w, "=== МОЯ КАРТОТЕКА ПРЕДМЕТІВ ===\n")
	fmt.Fprintf(w, "Предмети (%d):\n", len(subjects))

	for _, s := range subjects {
		fmt.Fprintf(w, "%d. %s - Оцінка: %d/12\n", s.ID, s.Name, s.Grade)
	}

	fmt.Fprintf(w, "\nВсього предметів: %d\n", len(subjects))
}

// POST /add
func addHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if r.Method != http.MethodPost {
		http.Error(w, "❌ Дозволено тільки POST", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "❌ Помилка читання даних", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	gradeStr := r.FormValue("grade")
	notes := r.FormValue("notes")

	if name == "" {
		http.Error(w, "❌ ПОМИЛКА: Назва предмету обов'язкова", http.StatusBadRequest)
		return
	}

	grade, err := strconv.Atoi(gradeStr)
	if err != nil || grade < 0 || grade > 12 {
		http.Error(w, "❌ ПОМИЛКА: Оцінка має бути від 0 до 12", http.StatusBadRequest)
		return
	}

	subject := Subject{
		ID:    nextID,
		Name:  name,
		Grade: grade,
		Notes: notes,
	}

	subjects = append(subjects, subject)
	nextID++

	fmt.Fprintln(w, "✅ ПРЕДМЕТ ДОДАНО УСПІШНО!\n")
	fmt.Fprintf(w, "ID: %d\n", subject.ID)
	fmt.Fprintf(w, "Назва: %s\n", subject.Name)
	fmt.Fprintf(w, "Оцінка: %d/12\n", subject.Grade)
	fmt.Fprintf(w, "Нотатки: %s\n", subject.Notes)
}

// GET /view?id=N
func viewHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if r.Method != http.MethodGet {
		http.Error(w, "❌ Дозволено тільки GET", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "❌ ПОМИЛКА: ID параметр обов'язковий", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "❌ ПОМИЛКА: Невірний ID", http.StatusBadRequest)
		return
	}

	for _, s := range subjects {
		if s.ID == id {
			fmt.Fprintln(w, "=== ПЕРЕГЛЯД ПРЕДМЕТУ ===\n")
			fmt.Fprintf(w, "ID: %d\n", s.ID)
			fmt.Fprintf(w, "Назва: %s\n", s.Name)
			fmt.Fprintf(w, "Оцінка: %d/12\n", s.Grade)
			fmt.Fprintf(w, "Нотатки: %s\n", s.Notes)
			return
		}
	}

	http.Error(w, fmt.Sprintf("❌ ПОМИЛКА: Предмет з ID=%d не знайдено", id), http.StatusNotFound)
}

// GET /stats
func statsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if r.Method != http.MethodGet {
		http.Error(w, "❌ Дозволено тільки GET", http.StatusMethodNotAllowed)
		return
	}

	if len(subjects) == 0 {
		fmt.Fprintln(w, "📊 Немає даних для статистики")
		return
	}

	sum := 0
	best := subjects[0]
	worst := subjects[0]

	for _, s := range subjects {
		sum += s.Grade
		if s.Grade > best.Grade {
			best = s
		}
		if s.Grade < worst.Grade {
			worst = s
		}
	}

	avg := float64(sum) / float64(len(subjects))

	fmt.Fprintln(w, "=== СТАТИСТИКА НАВЧАННЯ ===\n")
	fmt.Fprintf(w, "Всього предметів: %d\n", len(subjects))
	fmt.Fprintf(w, "Середній бал: %.1f/12\n", avg)
	fmt.Fprintf(w, "Найкраща оцінка: %d/12 (%s)\n", best.Grade, best.Name)
	fmt.Fprintf(w, "Найгірша оцінка: %d/12 (%s)\n", worst.Grade, worst.Name)
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/add", addHandler)
	http.HandleFunc("/view", viewHandler)
	http.HandleFunc("/stats", statsHandler)

	fmt.Println("🚀 Сервер запущено на http://localhost:8080")
	fmt.Println("📍 Доступні маршрути:")
	fmt.Println("   • GET /")
	fmt.Println("   • GET /stats")
	fmt.Println("   • POST /add")
	fmt.Println("   • GET /view?id=1")
	fmt.Println("⏹️  Для зупинки натисніть Ctrl+C")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
