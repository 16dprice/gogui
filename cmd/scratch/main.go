package main

import "fmt"

type Speaker interface {
	Speak() string
	Greet() string
}

type BaseSpeaker struct{}

func (BaseSpeaker) Speak() string { return "..." }
func (BaseSpeaker) Greet() string { return "hi!" }

type Dog struct {
	BaseSpeaker
}

func (Dog) Speak() string { return "woof" }

func main() {
	d := Dog{}

	fmt.Printf("%s\n", d.Greet())
	fmt.Printf("%s\n", d.Speak())
}
