package api

import (
	"backendfromgo/sujal/data"
	"encoding/json"
	"net/http"
)


func Handleregister( w http.ResponseWriter , r *http.Request)  {
	if r.Method == http.MethodPost{
		var Users data.Datastructure
		json_data:= json.NewDecoder(r.Body).Decode(&Users)
		
				if json_data != nil {
				http.Error(w, "Invalid JSON", http.StatusBadRequest)
				return}

		data.Add_data(Users)
        w.WriteHeader(http.StatusCreated)
		w.Write([]byte("ok"))



	}else{
		http.Error(w,"Unsuported Method",http.StatusMethodNotAllowed)
	}
}