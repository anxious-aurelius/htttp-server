package main

import (
	"fmt"
	"log"
	"net/http"
)

const Address string = ":9999"

func handleHello(rw http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" || r.Method == "POST" {
		responseString := fmt.Sprintf("Hello via %s.\n", r.Method)
		_, err := rw.Write([]byte(responseString))
		if err != nil {
			log.Println(err)
		}
	} else {
		_, err := rw.Write([]byte("Method not allowed.\n"))
		if err != nil {
			log.Println(err)
		}
	}
}

func handleGoodbye(rw http.ResponseWriter, r *http.Request) {
	_, err := rw.Write([]byte("This is the goodbye page."))
	if err != nil {
		log.Println(err)
	}

}

func main() {

	mux := http.NewServeMux()
	mux.HandleFunc("/hello", handleHello)
	mux.HandleFunc("/goodbye", handleGoodbye)

	err := http.ListenAndServe(Address, mux)
	if err != nil {
		log.Fatal(err)
	}
}
