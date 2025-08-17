package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Pallinder/sillyname-go"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, getMessage())
	})

	fmt.Println("App1 running on :8080")
	http.ListenAndServe(":8080", nil)
}

func getMessage() (result string) {
	date := time.Now().Format(time.RFC822)
	message := fmt.Sprintf("[%s]: Hello, %s, this is App1", date, sillyname.GenerateStupidName())
	return message
}
