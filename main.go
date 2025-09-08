package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"os"
	"sync"
)

var (
	weekTotal  float64 = 0.0
	dailyTotal         = map[string]float64{
		"Monday":    0.0,
		"Tuesday":   0.0,
		"Wednesday": 0.0,
		"Thursday":  0.0,
		"Friday":    0.0,
	}
	scheduledSlots = make(map[string]bool)
	scheduleLocked = false // for map[USER]bool multiple users

	mu   sync.Mutex
	tmpl *template.Template
)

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
	Name  string
	Netid string
	Days  []string
	Hours []string
}
type RegistrationForm struct {
	Name     string
	Netid    string
	Password string
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	// load base + index (which defines "content")
	tmpl.ExecuteTemplate(w, "base.html", nil)
}

func scheduleHandler(w http.ResponseWriter, r *http.Request) {
	// parses data and excecutes template
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Form parse error", http.StatusBadRequest)
		return
	}

	data := SchedulePage{
		Name:  r.FormValue("name"),
		Netid: r.FormValue("netid"),
		Days:  []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday"},
		Hours: []string{"08", "09", "10", "11", "12", "01", "02", "03", "04", "05"},
	}
	scheduleLocked = false

	// if data.Name == "" {
	// 	data.Errors["username"] = "Username is required"
	// }
	tmpl.ExecuteTemplate(w, "schedule.html", data)
}
func signinHandler(w http.ResponseWriter, r *http.Request) {
	// executes signin template within the index
	user := RegistrationForm{
		Name:     r.FormValue("name"),
		Netid:    r.FormValue("netid"),
		Password: r.FormValue("password"),
	}

	tmpl.ExecuteTemplate(w, "signin.html", user)
}
func approvalHandler(w http.ResponseWriter, r *http.Request) {
	// reads data from json and executes template
	data, err := os.ReadFile("data/schedule.json")
	if err != nil {
		http.Error(w, "Could not read schedule", 500)
		return
	}
	var sched struct {
		Username   string             `json:"username"`
		Netid      string             `json:"netid"`
		DailyTotal map[string]float64 `json:"daily_total"`
		Booked     map[string]bool    `json:"hours_scheduled"`
		WeekTotal  float64            `json:"week_total"`
	}
	if err := json.Unmarshal(data, &sched); err != nil {
		http.Error(w, "Invalid schedule data", 500)
		return
	}
	tmpl.ExecuteTemplate(w, "approval.html", sched)
}
func declineHandler(w http.ResponseWriter, r *http.Request) {
	// removes json file and unlocks schedule
	err := os.Remove("data/schedule.json")
	if err != nil {
		http.Error(w, "Failed to decline schedule", 500)
		return
	}
	scheduleLocked = false
	fmt.Fprint(w, "<p>Schedule declined.❌</p>")
}
func acceptHandler(w http.ResponseWriter, r *http.Request) {
	// removes json file and confirms acceptance
	err := os.Remove("data/schedule.json")
	if err != nil {
		http.Error(w, "Failed to accept schedule", 500)
		return
	}
	scheduleLocked = false
	fmt.Fprint(w, "<p>Schedule accepted.✅</p>")
}
func adminHandler(w http.ResponseWriter, r *http.Request) {
	// checks if json file exists and executes template
	_, err := os.Stat("data/schedule.json")
	fileExists := err == nil
	tmpl.ExecuteTemplate(w, "admin.html", struct{ FileExists bool }{fileExists})
}
func bookSlotHandler(w http.ResponseWriter, r *http.Request) {
	// books or unbooks a slot, updates totals, returns updated slot + totals
	day := r.FormValue("day")
	hour := r.FormValue("hour")
	minute := r.FormValue("minute")
	slotKey := fmt.Sprintf("%s-%s-%s", day, hour, minute)

	mu.Lock()
	defer mu.Unlock()
	// If schedule is locked, do not allow changes

	var booked bool
	if !scheduleLocked {
		if scheduledSlots[slotKey] {
			// unbook
			scheduledSlots[slotKey] = false
			dailyTotal[day] -= 0.16667
			weekTotal -= 0.16667
			booked = false
		} else {
			// book
			scheduledSlots[slotKey] = true
			dailyTotal[day] += 0.16667
			weekTotal += 0.16667
			booked = true
		}
	} else {
		booked = scheduledSlots[slotKey]
	}

	if minute == "0" {
		minute = "00"
	}

	log.Printf("%s: %s:%s booked=%v\n", day, hour, minute, booked)
	//Validation for hours
	var err string
	if dailyTotal[day] > 9.0 {
		err = "Warning: too many hours scheduled for this day! Less than 9 hours required."
	} else if dailyTotal[day] < 3.0 {
		err = "Warning: Not enough hours scheduled for this day! At least 3 hours per shift."
	}
	var errWeek string
	if weekTotal >= 40.0 {
		errWeek = "Warning: No more than 40 hours per week."
	} else if weekTotal < 20.0 {
		errWeek = "Warning: Atleast 20 hours per week."
	}

	// Return updated slot + totals
	var bg string
	if booked {
		bg = "#002E5D"
	} else {
		bg = "white"
	}
	//encodes the totals and errors
	html := fmt.Sprintf(`
		<div style="background:%s; color:white;">%s:%s</div>
		<div id="%s-total" hx-swap-oob="true">%s: %.2f hrs</div>
		<div id="week-total" hx-swap-oob="true">Week: %.2f hours</div>
		<div id="week-error" hx-swap-oob="true" style="color:red;">%s</div>
		<div id="%s-error" hx-swap-oob="true" style="color:red;">%s</div>
	`, bg, hour, minute, day, day, dailyTotal[day], weekTotal, errWeek, day, err)

	w.Write([]byte(html))
}

func saveScheduleHandler(w http.ResponseWriter, r *http.Request) {
	// saves schedule to json file
	mu.Lock()
	defer mu.Unlock()
	netid := r.FormValue("netid")
	scheduleLocked = true

	// persist data

	err := ScheduleToFile("./data/schedule.json", SchedulePage{Name: r.FormValue("name"), Netid: netid})
	if err != nil {
		http.Error(w, "Failed to save schedule", 500)
		return
	}

	fmt.Fprint(w, "Pending Approval, Please wait...")
}
func ScheduleToFile(filename string, user SchedulePage) error {

	// Round dailyTotal values
	roundedDaily := make(map[string]float64)
	for k, v := range dailyTotal {
		roundedDaily[k] = math.Round(v*100) / 100 // round to 2 decimal places
	}
	roundedWeek := math.Round(weekTotal*100) / 100

	savedData := struct {
		Username   string             `json:"username"`
		Netid      string             `json:"netid"`
		DailyTotal map[string]float64 `json:"daily_total"`
		Booked     map[string]bool    `json:"hours_scheduled"`
		WeekTotal  float64            `json:"week_total"`
	}{
		Username:   user.Name,
		Netid:      user.Netid,
		DailyTotal: roundedDaily,
		Booked:     scheduledSlots,
		WeekTotal:  roundedWeek,
	}

	// Convert to JSON
	jsonBytes, err := json.MarshalIndent(savedData, "", "  ")
	if err != nil {
		return err
	}

	// Write to file (overwrites existing)
	log.Printf("Schedule saved: %+v\n", savedData)
	return os.WriteFile(filename, jsonBytes, 0644)
}

// Loads file data if it exists
func loadSchedule(filename string) error {
	// Read file
	data, err := os.ReadFile(filename)
	if err != nil {
		return err // file might not exist on first run
	}

	var sched struct {
		DailyTotal map[string]float64 `json:"daily_total"`
		Booked     map[string]bool    `json:"hours_scheduled"`
		WeekTotal  float64            `json:"week_total"`
	}
	if err := json.Unmarshal(data, &sched); err != nil {
		return err
	}

	dailyTotal = sched.DailyTotal
	scheduledSlots = sched.Booked
	weekTotal = sched.WeekTotal

	return nil
}
func main() {
	// load and run server
	if err := loadSchedule("./schedule.json"); err != nil {
		log.Println("No saved schedule found, starting fresh")
	}
	tmpl = template.Must(template.New("").Funcs(template.FuncMap{
		"seq": seq,
		"mul": mul,
	}).ParseGlob("templates/*.html"))

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/schedule", scheduleHandler)
	http.HandleFunc("/approval", approvalHandler)
	http.HandleFunc("/admin", adminHandler)
	http.HandleFunc("/decline", declineHandler)
	http.HandleFunc("/accept", acceptHandler)
	http.HandleFunc("/book", bookSlotHandler)
	http.HandleFunc("/submit", saveScheduleHandler)
	http.HandleFunc("/signin", signinHandler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	log.Println("Server running on http://localhost:3000")
	err := http.ListenAndServe(":3000", nil)
	if err != nil {
		log.Fatal(err)
	}
}
