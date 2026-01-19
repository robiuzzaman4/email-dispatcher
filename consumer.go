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

		// formatedMessage := fmt.Sprintf("To: %s\r\nSubject: Hello Pakhi\r\n\r\n%s\r\n", recipient.Email, "Miss You Pakhi!")
		// msg := []byte(formatedMessage)

		msg, err := exicuteTemplate(recipient)
		if err != nil {
			fmt.Printf("Worker %d: Error parsing template for %s\n", id, recipient.Email)
			continue
		}

		fmt.Printf("Worker %d: Sending email to %s\n", id, recipient.Email)

		err = smtp.SendMail(smtpHost+":"+smtpPort, nil, "ruhan@mail.com", []string{recipient.Email}, []byte(msg))
		if err != nil {
			log.Fatal(err)
		}

		time.Sleep(5 * time.Millisecond)

		fmt.Printf("Worker %d: Sent email to %s\n", id, recipient.Email)

	}

}
