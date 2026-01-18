package main

import (
	"fmt"
	"log"
	"net/http"
)

const Address string = ":9999"

type Message struct {
	message string
}

func handleHello(rw http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" || r.Method == "POST" {
		responseString := fmt.Sprintf("Hello via %s.\n", r.Method)
		rw.Write([]byte(responseString))
	} else {
		rw.Write([]byte("Method not allowed.\n"))
	}
}

func handleGoodbye(rw http.ResponseWriter, r *http.Request) {
	rw.Write([]byte("This is the goodbye page."))
}

func (m Message) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/hello" {
		handleHello(rw, r)
	} else if r.URL.Path == "/goodbye" {
		handleGoodbye(rw, r)
	} else {
		rw.WriteHeader(http.StatusNotFound)
		rw.Write([]byte("The page you are looking for doesn't exist."))
	}
}

func main() {
	handler := Message{message: "Hello World!!"}
	err := http.ListenAndServe(Address, handler)
	if err != nil {
		log.Fatal(err)
	}
}
