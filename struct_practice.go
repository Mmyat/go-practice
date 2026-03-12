package main
import (
	"fmt"
)
type Person struct {
	Name string
	Age  int
}
func main() {
	// ၁။ Struct ကို ကြေညာခြင်းနှင့် တန်ဖိုးထည့်ခြင်း
	person1 := Person{Name: "Aung Aung", Age: 25}
	person2 := Person{Name: "Ma Ma", Age: 30}
	fmt.Println("Person 1:", person1)
	fmt.Println("Person 2:", person2)
	// ၂။ Struct Field များကို အသုံးပြုခြင်း
	fmt.Printf("%s is %d years old.\n", person1.Name, person1.Age)
	// ၃။ Struct Field များကို ပြင်ဆင်ခြင်း
	person1.Age = 26
	fmt.Printf("After birthday, %s is now %d years old.\n", person1.Name, person1.Age)
	// ၄။ Struct ကို Function သို့ ပေးပို့ခြင်း
	printPersonInfo(person2)
}

func printPersonInfo(p Person) {
	fmt.Printf("%s is %d years old.\n", p.Name, p.Age)
}