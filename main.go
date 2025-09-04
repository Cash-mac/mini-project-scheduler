package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

var tmpl *template.Template
var booked = make(map[string]map[string]bool)

func seq(start, end int) []int {
	s := make([]int, end-start+1)
	for i := range s {
		s[i] = start + i
	}
	return s
}

func mul(a, b int) int {
	return a * b
}

type SchedulePage struct {
	Days  []string
	Hours []string
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	// load base + index (which defines "content")
	tmpl.ExecuteTemplate(w, "base.html", nil)
}

func scheduleHandler(w http.ResponseWriter, r *http.Request) {
	data := SchedulePage{
		Days:  []string{"Mon", "Tue", "Wed", "Thu", "Fri"},
		Hours: []string{"08", "09", "10", "11", "12", "01", "02", "03", "04", "05"},
	}
	tmpl.ExecuteTemplate(w, "schedule.html", data)
}

func approvalHandler(w http.ResponseWriter, r *http.Request) {
	// return only the approval fragment
	tmpl.ExecuteTemplate(w, "approval.html", nil)
}
func bookSlotHandler(w http.ResponseWriter, r *http.Request) {
	day := r.FormValue("day")
	hour := r.FormValue("hour")
	minute := r.FormValue("minute")
	if minute == "0" {
		minute = "00"
	}
	// Save booking (in memory, DB, etc)
	// Return a fragment to show booked slot
	log.Printf("Booked: %s %s:%s min\n", day, hour, minute)
	html := fmt.Sprintf(
		`<div style="background:lightblue; color="white";>%s:%s</div>`, hour, minute,
	)
	w.Write([]byte(html))
}

func main() {
	tmpl = template.Must(template.New("").Funcs(template.FuncMap{
		"seq": seq,
		"mul": mul,
	}).ParseGlob("templates/*.html"))

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/schedule", scheduleHandler)
	http.HandleFunc("/approval", approvalHandler)
	http.HandleFunc("/book", bookSlotHandler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	log.Println("Server running on httplocalhost:3000")
	err := http.ListenAndServe(":3000", nil)
	if err != nil {
		log.Fatal(err)
	}
}
