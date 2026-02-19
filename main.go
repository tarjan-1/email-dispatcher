package main

import (
	"sync"
)

type Recipient struct {
	Name  string
	Email string
}


func main() {
	// unbuffered channel
	recipientChannel := make(chan Recipient)

	go loadRecipient("./emails.csv", recipientChannel)
	
	var wg sync.WaitGroup
	workerCount := 5
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go emailWorker(i, recipientChannel, &wg)
	}

	wg.Wait()
}