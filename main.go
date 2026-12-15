package main

import (
	"fmt"
	"strconv"
)

type Slot struct {
	Time   string
	Client string
}

type Scheduler struct {
	slots []Slot
}

func main() {
	scheduler := Scheduler{}
	fmt.Println("Hello, what is your name?")
	var name string
	if _, err := fmt.Scan(&name); err != nil {
		return
	}
	fmt.Println(fmt.Printf("Hi, %s\n", name))
	fmt.Println("Commands: add, book, cancel, move, list, free, exit")

	for {
		var cmd string
		if _, err := fmt.Scan(&cmd); err != nil {
			return
		}
		switch cmd {
		case "exit":
			exit()
			return
		case "add":
			var t string
			if _, err := fmt.Scan(&t); err != nil {
				return
			}
			scheduler.addSlot(t)
		case "list":
			scheduler.listSlots()
		case "free":
			scheduler.freeSlots()
		case "book":
			var t, client string
			if _, err := fmt.Scan(&t, &client); err != nil {
				return
			}
			scheduler.bookSlot(t, client)
		case "cancel":
			var t string
			if _, err := fmt.Scan(&t); err != nil {
				return
			}
			scheduler.cancelSlot(t)
		case "move":
			var from, to string
			if _, err := fmt.Scan(&from, &to); err != nil {
				return
			}
			scheduler.moveSlot(from, to)
		default:
			fmt.Println("Unknown command. Please try again.")

		}
	}
}

func exit() {
	fmt.Println("Goodbye!")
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

func (s *Scheduler) findSlot(t string) int {
	for i := range s.slots {
		if s.slots[i].Time == t {
			return i
		}
	}
	return -1
}

func (s *Scheduler) addSlot(t string) {
	if !validTime(t) {
		return
	}
	if s.findSlot(t) != -1 {
		fmt.Println("Time slot already exists.")
		return
	}

	pos := len(s.slots)
	for i := range s.slots {
		if minutes(s.slots[i].Time) > minutes(t) {
			pos = i
			break
		}
	}
	s.slots = append(s.slots, Slot{})

	for j := len(s.slots) - 1; j > pos; j-- {
		s.slots[j] = s.slots[j-1]
	}
	s.slots[pos] = Slot{Time: t}
	fmt.Println(fmt.Printf("Added time slot at %s.\n", t))
}

func (s *Scheduler) listSlots() {
	if len(s.slots) == 0 {
		fmt.Println("No time slots available.")
		return
	}
	for _, slot := range s.slots {
		if slot.Client == "" {
			fmt.Printf("%s - Free\n", slot.Time)
		} else {
			fmt.Printf("%s - Booked by %s\n", slot.Time, slot.Client)
		}
	}
}

func (s *Scheduler) bookSlot(t string, client string) {
	if !validTime(t) {
		return
	}
	i := s.findSlot(t)
	if i == -1 {
		fmt.Println("Time slot does not exist.")
		return
	}
	if s.slots[i].Client != "" {
		fmt.Println("Time slot is already booked.")
		return
	}
	s.slots[i].Client = client
	fmt.Printf("Booked time slot at %s for %s\n", t, client)
}

func (s *Scheduler) cancelSlot(t string) {
	if !validTime(t) {
		return
	}
	i := s.findSlot(t)
	if i == -1 {
		fmt.Println("Time slot does not exist.")
		return
	}
	if s.slots[i].Client == "" {
		fmt.Println("Time slot is not booked.")
		return
	}
	client := s.slots[i].Client
	s.slots[i].Client = ""
	fmt.Printf("Cancelled time slot at %s for %s\n", t, client)
}

func (s *Scheduler) freeSlots() {
	if len(s.slots) == 0 {
		fmt.Println("No time slots available.")
		return
	}
	count := 0
	for _, slot := range s.slots {
		if slot.Client == "" {
			count++
		}
	}
	fmt.Printf("Number of free slots: %d\n", count)
}

func (s *Scheduler) moveSlot(from string, to string) {
	if !validTime(from) || !validTime(to) {
		return
	}
	i := s.findSlot(from)
	if i == -1 {
		fmt.Println("Source time slot does not exist.")
		return
	}
	if s.slots[i].Client == "" {
		fmt.Printf("No one is booked at %s.\n", from)
		return
	}
	j := s.findSlot(to)
	if j == -1 {
		fmt.Println("Destination time slot does not exist.")
		return
	}
	if s.slots[j].Client != "" {
		fmt.Println("Cannot move booked slot to an existing slot.")
		return
	}
	s.slots[j].Client = s.slots[i].Client
	s.slots[i].Client = ""
	fmt.Printf("Moved time slot from %s to %s\n", from, to)
}
