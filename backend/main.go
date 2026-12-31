package main

import (
	"encoding/json"
	"log"
	"net/http"

)

type User struct {
	ID int `json:"id"`
	Name string `json:"name"`
}

func getUser(w http.ResponseWriter, r *http.Request) {
	user := User{ID: 1, Name: "Gerardo"}
	json.NewEncoder(w).Encode(user)

}

func main() {
	http.HandleFunc("/user", getUser)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
