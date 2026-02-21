package main

import (
	"bytes"
	"html/template"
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

func executeTemplate(recipient Recipient) (string, error) {
	tmpl, err := template.ParseFiles("email.tmpl")
	if err != nil {
		return "", err	
	}
	var tpl bytes.Buffer
	if err := tmpl.Execute(&tpl, recipient); err != nil {
		return "", err
	}
	return tpl.String(), nil
}