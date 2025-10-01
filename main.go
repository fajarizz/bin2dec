package main

import (
	"fmt"
	"math"
	"strconv"
)

func main() {
	input := 1011
	str := strconv.Itoa(input)
	result := 0

	func() {
		for i := 0; i < len(str); i++ {
			reverseIndex := len(str) - i - 1
			fmt.Println("reverseIndex:", reverseIndex)
			digit := int(str[i] - '0')
			fmt.Println("digit:", digit)
			des := int(math.Pow(2, float64(reverseIndex)))
			fmt.Println("des:", des)
			result += digit * des
		}
	}()

	fmt.Println(result)
}
