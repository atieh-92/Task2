package main

import (
	"fmt"
	"math/rand"
	"time"
)

func sendEmail(email string) {
	fmt.Println("Sending to", email)
	time.Sleep(time.Duration(rand.Intn(3)+1) * time.Second)
	fmt.Println("Successfully sent to", email)
}
