package iteration

import (
	"fmt"
	"strings"
)

func ExampleRepeat() {
	output := "Ba" + Repeat("nana", 2)
	fmt.Println(output)
}

// Repeat return the input character repeate repeatition times. If repeatition is zero or less, it defaults it to five.
func Repeat(character string, repeatition int) string {
	if repeatition <= 0 {
		repeatition = 5
	}
	var repeated strings.Builder
	for i := 0; i < repeatition; i++ {
		repeated.WriteString(character)
	}
	return repeated.String()
}
