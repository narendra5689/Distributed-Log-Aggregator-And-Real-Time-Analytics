package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

type LogEvent struct {
	Application string    `json:"application"`
	Level       string    `json:"level"`
	Message     string    `json:"message"`
	TimeStamp   time.Time `json:"timestamp"`
}

func main() {
	var auth LogEvent
	arr := []string{"Info", "Warn", "Error", "Debug"}
	for i := 0; i < 10; i++ {
		findlevel := rand.Intn(4)
		auth = LogEvent{
			Application: "Payment Service",
			Level:       arr[findlevel],
			Message:     "Invalid Cred",
			TimeStamp:   time.Now(),
		}
		jsondata, err := json.Marshal(auth)
		if err != nil {
			fmt.Println(err)
			return
		}
		bytedata := bytes.NewBuffer(jsondata)
		resp, err := http.Post("http://localhost:8080/api/v1/ingest", "application/json", bytedata)
		if err != nil {
			fmt.Println(err)
			return
		}
		if resp.StatusCode == 202 {
			defer resp.Body.Close()
		}

		sleeptime := rand.Intn(5) + 5
		time.Sleep(time.Second * time.Duration(sleeptime))
	}
}
