package main

import (
	"log"
	"net/http"
)

func main() {


	fileServer := http.FileServer(http.Dir("./static"))

	http.Handle("/", fileServer)

	http.Handle("/hello" , )
	// http.Handle("/hello" , )

	println("Server is running on 8000")

	if err := http.ListenAndServe(":8000", nil); err != nil {
		log.Fatal(err)
	}
}