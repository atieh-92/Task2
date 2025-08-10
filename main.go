package main

import (
	"math/rand"
	"sync"
	"time"
)

const workerCount = 3

func main() {
	rand.Seed(time.Now().UnixNano())

	emails := []string{
		"atieheskandari@yahoo.com",
		"atieh.eskandari2@gmail.com",
		"moeen.eskandari@yahoo.com",
		"Atieh.Eskandari@shahroodut.ac.ir",
		"mitra90@gmail.com",
		"nima@gmail.com",
	}

	jobs := make(chan string, len(emails))
	var wg sync.WaitGroup

	for i := 1; i <= workerCount; i++ {
		go worker(i, jobs, &wg)
	}

	for _, email := range emails {
		wg.Add(1)
		jobs <- email
	}

	close(jobs)

	wg.Wait()

	println(" All emails have been sent.")
}
