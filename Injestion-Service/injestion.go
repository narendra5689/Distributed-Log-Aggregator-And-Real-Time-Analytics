package main

import (
	"fmt"
	"io"
	"net/http"
)

func ingestHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Request Recived")
	body, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println(err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusAccepted)
	fmt.Println(string(body))
}
func main() {
	http.HandleFunc("/api/v1/ingest", ingestHandler)
	fmt.Println("server running at port 8080:")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("server failed to run!")
	}

}
