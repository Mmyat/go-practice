package main

import (
	"fmt"
	"sort"
)

func main() {
	// ၁။ Map ကို ကြေညာပြီး တန်ဖိုးထည့်ခြင်း
	ages := map[string]int{
		"Aung Aung": 25,
		"Ma Ma":     30,
	}
	fmt.Println("Initial Map:", ages)

	// ၂။ Element တစ်ခုကို ဖျက်ခြင်း (Ma Ma ကို ဖျက်မည်)
	delete(ages, "Ma Ma")
	fmt.Println("After delete:", ages)

	// ၃။ Key ရှိ/မရှိ စစ်ဆေးခြင်း (Comma ok idiom)
	val, ok := ages["Kyaw Kyaw"]
	if ok {
		fmt.Println("Kyaw Kyaw's age is", val)
	} else {
		fmt.Println("Kyaw Kyaw not found.")
	}

	// ၄။ Map ကို Loop ပတ်ခြင်း (အစီအစဉ်မကျနိုင်ပါ)
	testScores := map[string]int{
		"Charlie": 88,
		"Alice":   95,
		"Bob":     72,
	}
	fmt.Println("\nUnordered Iteration:")
	for name, score := range testScores {
		fmt.Printf("Name: %s, Score: %d\n", name, score)
	}

	// ၅။ Map ကို အစီအစဉ်တကျ (Sorted) ထုတ်ခြင်း
	// (က) Key များကို Slice ထဲထည့်ပါ
	var names []string
	for name := range testScores {
		names = append(names, name)
	}

	// (ခ) Slice ကို Alphabetical order အတိုင်း Sort လုပ်ပါ
	sort.Strings(names)

	// (ဂ) Sort ဖြစ်သွားသော Slice ကိုသုံးပြီး Map ထဲကတန်ဖိုးကို ထုတ်ပါ
	fmt.Println("\nSorted Iteration:")
	for _, name := range names {
		fmt.Printf("Name: %s, Score: %d\n", name, testScores[name])
	}
}