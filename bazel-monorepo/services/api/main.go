// Command api serves the Tasklane API.
package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/tasklane/tasklane/libs/billing"
	"github.com/tasklane/tasklane/libs/tasks"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/tasks", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]tasks.Task{{ID: "tsk_1", ProjectID: "prj_1", Title: "Ship onboarding", Status: tasks.InProgress}})
	})
	mux.HandleFunc("GET /api/plans", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]billing.Plan{billing.Free, billing.Team})
	})
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
