package main

import (
	"fmt"
	"sync"
)

func worker(id int, jobs <-chan string, wg *sync.WaitGroup) {
	for email := range jobs {
		fmt.Printf("Worker %d received the email %s\n", id, email)
		sendEmail(email)
		wg.Done()
	}
}
