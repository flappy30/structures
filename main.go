package main

import (
	"fmt"
	"time"
	"unicode/utf8"
)

var timeNow = time.Now()
var timeToString = timeNow.Format("15:04")
var userData User
// var newChangedMessage string

type Message struct {
	message       string
	departureTime string
	isChanged bool
}

type User struct {
	nickName string
	description string
	age int
	phoneNumber string
}

type Registration interface {
	enterDataData()
	NewUser()
	createUser()
}

func main() {
	ptrUserData := &userData

	ptrUserData.enterData()
	ptrUserData.checkDataNewUser()
	// ptrUserData.createUser()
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

// func lengthdescription(d string) int {
// 	description := utf8.RuneCountInString(d)
// 	return description
// }

func (u *User) newMessage() {
	var m string
	fmt.Println("Введите сообщение...")
	fmt.Scanln(&m)
	
	newMessage := Message { 
	message: m,
	departureTime: timeToString,
	}
	
	fmt.Println("Исходное сообщение:")
	fmt.Println(newMessage.message, newMessage.departureTime)
	fmt.Println("")
	
	// fmt.Println("Изменить сообщение...")
	// fmt.Scanln(&newChangedMessage)
	// newMessage.ChangeMessage(newChangedMessage)
}

func (u *User) checkDataNewUser() (User) {
	var Error string

	// fmt.Println("начал выполнение")
	if u.nickName == "" {
		Error = "Error: Некорректное имя!"
		return User{}
	}

	if utf8.RuneCountInString(u.description) > 75 {
		Error = "Error: Слишком длинное описание!"
		return User{}
	}

	if u.age < 6 {
		Error = "Error: Слишком юный возраст!"
		return User{}
	} else if u.age > 150 {
		Error = "Error: Слишком большой возраст!"
		return User{}
	}

	if u.phoneNumber == "" {
		Error = "Error: Некорректный номер телефона!"
		return User{}
	}

	if Error != "" {
		fmt.Println(Error)
		return User{}
	} 
		
	return *u
}

// func (u *User) createUser() {
// 	_, Error := u.checkDataNewUser()
// 	if Error != "" {
// 		fmt.Println(Error)
// 	} else {
// 		fmt.Println("Никнейм:", u.nickName)
// 		fmt.Println("Описание профиля:", u.description)
// 		fmt.Println("Возраст:", u.age)
// 		fmt.Println("Номер телефона:", u.phoneNumber)
// 	}
// }

func (u *User) enterData() {
	fmt.Println("Введите никнейм:")
	fmt.Scanln(&u.nickName)
	fmt.Println("")

	fmt.Println("Введите описание (необязатльно):")
	fmt.Scanln(&u.description)
	fmt.Println("")

	fmt.Println("Введите возраст")
	fmt.Scanln(&u.age)
	fmt.Println("")

	fmt.Println("Введите номер телефона:")
	fmt.Scanln(&u.phoneNumber)
	fmt.Println("")
}