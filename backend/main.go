package main

import (
	//"context"
	//"gorm.io/driver/postgres"
	//"gorm.io/gorm"
	"encoding/json"
	"net/http"
	"log"
)

//type User struct {
//	gorm.Model
//	ID string
//	Name string
//	Email string
//	Password string
//}

type User struct {
	ID	int `json:"id"` 
	Name	string `json:"name"` 
}

func getUser(w http.ResponseWriter, r *http.Request) {
	user := User{ID: 1, Name: "Gerardo"}
	json.NewEncoder(w).Encode(user)
}

func main() {
	// Database
	//dsn := "host=localhost user=gorm password=gorm port=9920 sslmode=disable"
	//db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	//if err != nil {
//		panic("failed to connect database")
//	}
	//ctx := context.Background()

//	db.AutoMigrate(&User{})

	//r := mux.NewRouter()
	http.HandleFunc("/users/{id}", getUser)
	//r.HandleFunc("/add_product", postProduct).Methods("POST")
	log.Fatal(http.ListenAndServe(":8080", nil))

}

