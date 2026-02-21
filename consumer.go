package main

import (
	"fmt"
	"log"
	"net/smtp"
	"sync"
	"time"
)

func emailWorker(id int, ch chan Recipient, wg *sync.WaitGroup) {
	defer wg.Done()
	for recipient := range ch {
		smtpHost := "localhost"
		smtpPort := "1025"

		// formattedMsg := fmt.Sprintf("To: %s\r\nSubject: Test Email\r\n\r\n%s\r\n", recipient.Email, "Just testing our email campaign.")
		// msg := []byte(formattedMsg)

		// using template
		msg, err := executeTemplate(recipient)
		if err != nil {
			fmt.Printf("Worker %d Error parsing template for %s: %v\n", id, recipient.Email, err)
			continue
		}

		fmt.Printf("Worker %d sending email to %s\n", id, recipient.Email)

		err = smtp.SendMail(smtpHost+":"+smtpPort, nil, "tarjanbawankule1@gmail.com", []string{recipient.Email}, []byte(msg))
		if err != nil {
			log.Fatal(err)
		}

		time.Sleep(50 * time.Millisecond) // Simulate time taken to send an email	

		fmt.Printf("Worker %d sent email to %s\n", id, recipient.Email)
	}
}