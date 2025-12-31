package main

import (
	"backendfromgo/sujal/api"
	"fmt"
	"net/http"
)

func main()  {
	Multi_route:= http.NewServeMux()
	Multi_route.HandleFunc("/register",api.Handleregister)
	Multi_route.HandleFunc("/getallusers",api.Loadalluser)

	
	err:= http.ListenAndServe(":3334",Multi_route)
	if err!=nil{
		fmt.Println("error while coneecting to server")
	}
}