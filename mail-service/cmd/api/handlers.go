package main

import (
	"fmt"
	"log"
	"net/http"
)

type JSONPayload struct {
	Name string `json:"name"`
	Data string `json:"data"`
}

func (app *Config) SendMail(w http.ResponseWriter, r *http.Request) {

	type mailMessage struct {
		From string `json:"from"`
		To string `json:"to"`
	    Subject  string `json:"subject"`
		Message string `json:"message"`
	}

	var requestPayload mailMessage
	err := app.readJSON(w, r, &requestPayload)

	if err != nil {
		app.errorJSON(w, err)
		log.Printf("mail service line %v %s\n", 28, err)
		return
	}


	msg := Message {
		From: requestPayload.From,
		To: requestPayload.To,
		Subject: requestPayload.Subject,
		Data: requestPayload.Message,
	}

	err = app.Mailer.SendSmtpMessage(msg)
	if err != nil {
		app.errorJSON(w, err)
		log.Printf("mail service line %v %s\n", 43, err)
		return
	}

	payload := jsonResponse  {
		Error: false,
		Message: fmt.Sprintf("sent to %s", requestPayload.To),
	} 
	
	app.writeJSON(w,http.StatusAccepted, payload)
	log.Printf("mail service line %v %v\n", 53, http.StatusAccepted)
}
