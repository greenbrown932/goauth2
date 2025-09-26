package main

import (
	"fmt"
	"log"
	"net/http"
)

func webTxtHandler(w http.ResponseWriter, r *http.Request) {
	user := getUserFromKeycloakSession()
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "Currently logged in user: %s\n", user)
}

func main() {
	fmt.Println("Hello, World!")

	//Log into keycloak methods
	login := loginKeycloak()
	if login {
		fmt.Println("Logged in successfully")
	} else {
		fmt.Println("Failed to log in")
	}

	// Print user to web
	http.HandleFunc("/web.txt", webTxtHandler)
	fmt.Println("Server starting on :8080")
	fmt.Println("Visit http://localhost:8080/web.txt to see logged in user")

	log.Fatal(http.ListenAndServe(":8080", nil))
}

func getUserFromKeycloakSession() string {

	return "John Doe"
}

func loginKeycloak() bool {
	log.Print("Logging into Keycloak...")
	return true
}
