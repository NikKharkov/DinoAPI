package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"
)

type Dinosaur struct {
	ID               int    `json:"id"`
	Name             string `json:"name"`
	ShortDescription string `json:"short_description"`
	LongDescription  string `json:"long_description"`
	Period           string `json:"period"`
	Length           string `json:"length"`
	Location         string `json:"location"`
	Diet             string `json:"diet"`
	Weight           string `json:"weight"`
	ImageURL         string `json:"image_url"`
}

var dinosaurs []Dinosaur

func main() {
	if err := loadDinosaurs(); err != nil {
		log.Fatal("Ошибка загрузки динозавров:", err)
	}

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))
	http.HandleFunc("/dinosaurs/search", searchDinosaurs)
	http.HandleFunc("/dinosaurs/random", getRandomDinosaur)
	http.HandleFunc("/dinosaurs", getAllDinosaurs)

	fmt.Println("🚀 Server starting on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func getRandomDinosaur(w http.ResponseWriter, r *http.Request) {
	if len(dinosaurs) == 0 {
		http.Error(w, "Нет динозавров в базе", http.StatusNotFound)
		return
	}

	rand.Seed(time.Now().UnixNano())
	randomIndex := rand.Intn(len(dinosaurs))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dinosaurs[randomIndex])
}

func searchDinosaurs(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")

	if query == "" {
		http.Error(w, "Параметр q обязателен", http.StatusBadRequest)
		return
	}

	var results []Dinosaur
	queryLower := strings.ToLower(query)

	for _, dino := range dinosaurs {
		if strings.Contains(strings.ToLower(dino.Name), queryLower) {
			results = append(results, dino)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

func getAllDinosaurs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dinosaurs)
}

func loadDinosaurs() error {
	file, err := os.ReadFile("data/dinosaurs.json")
	if err != nil {
		return fmt.Errorf("не могу прочитать файл: %v", err)
	}

	err = json.Unmarshal(file, &dinosaurs)
	if err != nil {
		return fmt.Errorf("ошибка парсинга JSON: %v", err)
	}

	fmt.Printf("✅ Загружено %d динозавров\n", len(dinosaurs))
	return nil
}
