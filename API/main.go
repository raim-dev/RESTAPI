package main

import (
	"api/src/router"
	"fmt"
	"log"
	"net/http"
)

func main() {

	r := router.Generates()
	fmt.Println("Server running on port 5000")
	log.Fatal(http.ListenAndServe(":8080", r))

}
