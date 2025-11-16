package main

import (
	"fmt"
	"time"
)

type Message struct {
	message       string
	departureTime string
	isChanged bool
}

var timeNow = time.Now()
var timeToString = timeNow.Format("15:04")
var newChangedMessage string

func main() {
	newMessage := Message { 
		message: "Привет, че как оно?",
		departureTime: timeToString,
		isChanged: false,
	}
	
	fmt.Println("Исходное сообщение:")
	fmt.Println(newMessage.message, newMessage.departureTime)
	fmt.Println("")
	
	fmt.Println("Изменить сообщение...")
	fmt.Scanln(&newChangedMessage)
	newMessage.ChangeMessage(newChangedMessage)
}

func (m *Message) ChangeMessage(modifiedMessage string) {
	if modifiedMessage != "" {
		m.message = modifiedMessage
		m.isChanged = true

		fmt.Println("Измененное сообщение:")
		fmt.Println(m.message, m.departureTime, "Изменено")
		fmt.Println()
	} else {
		fmt.Println(m.message, m.departureTime)
	}
}