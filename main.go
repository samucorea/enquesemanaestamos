package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// --- Month map ---
var months = map[string]time.Month{
	"ene": time.January,
	"feb": time.February,
	"mar": time.March,
	"abr": time.April,
	"may": time.May,
	"jun": time.June,
	"jul": time.July,
	"ago": time.August,
	"sep": time.September,
	"oct": time.October,
	"nov": time.November,
	"dic": time.December,
}

// --- Parse "Lun 02 feb" into time.Time ---
func parseSpanishDate(input string, year int) (time.Time, error) {
	parts := strings.Fields(input)

	if len(parts) < 3 {
		return time.Time{}, fmt.Errorf("invalid date format")
	}

	day := parts[1]
	monthStr := strings.ToLower(parts[2])

	month, ok := months[monthStr]
	if !ok {
		return time.Time{}, fmt.Errorf("invalid month")
	}

	var d int
	fmt.Sscanf(day, "%d", &d)

	return time.Date(year, month, d, 0, 0, 0, 0, time.UTC), nil
}

// --- Extract year from page ---
func extractYear(doc *goquery.Document) (int, error) {
	text := strings.TrimSpace(doc.Find(".month h2").First().Text())

	re := regexp.MustCompile(`\d{4}`)
	yearStr := re.FindString(text)

	if yearStr == "" {
		return 0, fmt.Errorf("year not found")
	}

	var year int
	fmt.Sscanf(yearStr, "%d", &year)
	return year, nil
}

// --- Weeks calculation ---
func weeksFromToday(initialDate time.Time) int {
	now := time.Now()

	start := time.Date(initialDate.Year(), initialDate.Month(), initialDate.Day(), 0, 0, 0, 0, time.UTC)
	end := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	diff := end.Sub(start)
	return int(diff.Hours() / 24 / 7)
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// --- HTTP handler ---
func handler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	url := "https://www.intec.edu.do/estudiantes/calendarios/calendario-trimestral"

	res, err := http.Get(url)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer res.Body.Close()

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	year, err := extractYear(doc)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	var eventDate time.Time

	doc.Find(".events .event").EachWithBreak(func(i int, s *goquery.Selection) bool {
		desc := strings.TrimSpace(s.Find(".desc").Text())

		if strings.Contains(desc, "Inicio de docencia") {
			dateStr := strings.TrimSpace(s.Find(".date").Text())

			// Handle ranges like "Lun 09 feb – Vie 10 abr"
			dateStr = strings.Split(dateStr, "–")[0]
			dateStr = strings.TrimSpace(dateStr)

			eventDate, err = parseSpanishDate(dateStr, year)
			return false
		}
		return true
	})

	if eventDate.IsZero() {
		http.Error(w, "event not found", 404)
		return
	}

	weeks := weeksFromToday(eventDate)
	futureDate := eventDate.AddDate(0, 0, 9*7)

	response := map[string]interface{}{
		"event":           "Inicio de docencia",
		"date":            eventDate.Format("2006-01-02"),
		"weeks":           weeks,
		"retirement_date": futureDate.Format("2006-01-02"),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/weeks", handler)

	fmt.Println("Server running on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}
