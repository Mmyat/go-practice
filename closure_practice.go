package main 
import "fmt"

func main() {
	numberSeq := func() func() int {
		x:=0
		return func() int {
			x++
			return x
		}
	}
	printSeq := numberSeq()
	fmt.Println(printSeq())
	fmt.Println(printSeq())
	fmt.Println(printSeq())
}