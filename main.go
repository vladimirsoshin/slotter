package main

import (
	"fmt"
	"strconv"
)

type Slot struct {
	Time   string
	Client string
}

var slots []Slot

func main() {
	fmt.Println("Hello, what is your name?")
	var name string
	if _, err := fmt.Scan(&name); err != nil {
		return
	}
	fmt.Println("Hi, " + name + "! I am Slotter, I will manage your schedule")
	fmt.Println("Commands: add, book, cancel, move, list, free, exit")

	for {
		var cmd string
		if _, err := fmt.Scan(&cmd); err != nil {
			return
		}
		switch cmd {
		case "exit":
			fmt.Println("Goodbye!")
			return
		case "add":
			var t string
			if _, err := fmt.Scan(&t); err != nil {
				return
			}
			addSlot(t)
		case "list":
			listSlots()
		case "free":
			freeSlots()
		case "book":
			var t, client string
			if _, err := fmt.Scan(&t, &client); err != nil {
				return
			}
			bookSlot(t, client)
		case "cancel":
			var t string
			if _, err := fmt.Scan(&t); err != nil {
				return
			}
			cancelSlot(t)
		case "move":
			var from, to string
			if _, err := fmt.Scan(&from, &to); err != nil {
				return
			}
			moveSlot(from, to)
		default:
			fmt.Println("Unknown command. Please try again.")

		}
	}
}

func minutes(t string) int {
	if len(t) != 5 || t[2] != ':' {
		return -1
	}
	for i, c := range t {
		if i != 2 && (c < '0' || c > '9') {
			return -1
		}
	}
	hours, err := strconv.Atoi(t[:2])
	if err != nil {
		return -1
	}
	minutes, err := strconv.Atoi(t[3:])
	if err != nil {
		return -1
	}
	if hours < 0 || hours > 23 || minutes < 0 || minutes > 59 {
		return -1
	}
	return hours*60 + minutes
}

func validTime(t string) bool {
	if minutes(t) == -1 {
		fmt.Println("Invalid time format. Please use HH:MM.")
		return false
	}
	return true
}

func findSlot(t string) int {
	for i := range slots {
		if slots[i].Time == t {
			return i
		}
	}
	return -1
}

func addSlot(t string) {
	if !validTime(t) {
		return
	}
	if findSlot(t) != -1 {
		fmt.Println("Time slot already exists.")
		return
	}

	pos := len(slots)
	for i := range slots {
		if minutes(slots[i].Time) > minutes(t) {
			pos = i
			break
		}
	}
	slots = append(slots, Slot{})

	for j := len(slots) - 1; j > pos; j-- {
		slots[j] = slots[j-1]
	}
	slots[pos] = Slot{Time: t}
	fmt.Println("Added time slot at " + t)
}

func listSlots() {
	if len(slots) == 0 {
		fmt.Println("No time slots available.")
		return
	}
	for _, slot := range slots {
		if slot.Client == "" {
			fmt.Printf("%s - Free\n", slot.Time)
		} else {
			fmt.Printf("%s - Booked by %s\n", slot.Time, slot.Client)
		}
	}
}

func bookSlot(t string, client string) {
	if !validTime(t) {
		return
	}
	i := findSlot(t)
	if i == -1 {
		fmt.Println("Time slot does not exist.")
		return
	}
	if slots[i].Client != "" {
		fmt.Println("Time slot is already booked.")
		return
	}
	slots[i].Client = client
	fmt.Printf("Booked time slot at %s for %s\n", t, client)
}

func cancelSlot(t string) {
	if !validTime(t) {
		return
	}
	i := findSlot(t)
	if i == -1 {
		fmt.Println("Time slot does not exist.")
		return
	}
	if slots[i].Client == "" {
		fmt.Println("Time slot is not booked.")
		return
	}
	client := slots[i].Client
	slots[i].Client = ""
	fmt.Printf("Cancelled time slot at %s for %s\n", t, client)
}

func freeSlots() {
	if len(slots) == 0 {
		fmt.Println("No time slots available.")
		return
	}
	count := 0
	for _, slot := range slots {
		if slot.Client == "" {
			count++
		}
	}
	fmt.Printf("Number of free slots: %d\n", count)
}

func moveSlot(from string, to string) {
	if !validTime(from) || !validTime(to) {
		return
	}
	i := findSlot(from)
	if i == -1 {
		fmt.Println("Source time slot does not exist.")
		return
	}
	if slots[i].Client == "" {
		fmt.Println("No one is booked at " + from)
		return
	}
	j := findSlot(to)
	if j == -1 {
		fmt.Println("Destination time slot does not exist.")
		return
	}
	if slots[j].Client != "" {
		fmt.Println("Cannot move booked slot to an existing slot.")
		return
	}
	slots[j].Client = slots[i].Client
	slots[i].Client = ""
	fmt.Printf("Moved time slot from %s to %s\n", from, to)
}
