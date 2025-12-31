package api

import (
	"backendfromgo/sujal/data"
	"encoding/json"
	"fmt"
	"net/http"
)

func Loadalluser(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")

		// Keep your variable name style
		json_data := json.NewEncoder(w).Encode(data.Getall())

		
		if json_data != nil { // only enter if error occurred
			http.Error(w, "Invalid conversion", http.StatusNotAcceptable)
			fmt.Println("Encode error:", json_data)
			return
		}

		fmt.Println("Users sent successfully")
	} else {
		http.Error(w, "Unsupported Method", http.StatusMethodNotAllowed)
	}
}
