package main

import (
	"log"
	"os/exec"
)

func main() {

	auth := exec.Command("go", "run", "./Auth-Service")
	payment := exec.Command("go", "run", "./Payment-Service")
	order := exec.Command("go", "run", "./Order-Service")

	auth.Stdout = log.Writer()
	payment.Stdout = log.Writer()
	order.Stdout = log.Writer()

	if err := auth.Start(); err != nil {
		log.Fatal(err)
	}

	if err := payment.Start(); err != nil {
		log.Fatal(err)
	}

	if err := order.Start(); err != nil {
		log.Fatal(err)
	}

	auth.Wait()
	payment.Wait()
	order.Wait()
}
