package main

import (
	"fmt"
	"math"
)

// Shape interface သည် Area() method တစ်ခုခုရှိရမည်ဟုသတ်မှတ်သည်
type Shape interface {
	Area() float64
}

// Rectangle struct
type Rectangle struct {
	Width  float64
	Height float64
}

// Rectangle အတွက် Area() method ကို implement လုပ်ခြင်း
// ဤ method ရှိသောကြောင့် Rectangle သည် Shape interface ကို satisfy လုပ်သည်
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Circle struct
type Circle struct {
	Radius float64
}

// Circle အတွက် Area() method ကို implement လုပ်ခြင်း
// ဤ method ရှိသောကြောင့် Circle သည် Shape interface ကို satisfy လုပ်သည်
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func main() {
	rect := Rectangle{Width: 10, Height: 5}
	circ := Circle{Radius: 7}
	// rect နှင့် circ တို့သည် Shape interface ကို implement လုပ်ထားသည်
	fmt.Printf("Rectangle Area: %f\n", rect.Area())
	fmt.Printf("Circle Area: %f\n", circ.Area())
}
