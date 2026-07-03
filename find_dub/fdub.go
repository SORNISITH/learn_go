package find_dub

import (
	"bufio"
	"fmt"
	"os"
)

func FindDupplicate() {
	counts := make(map[string]int)
	input := bufio.NewScanner(os.Stdin)

	for input.Scan() {
		counts[input.Text()]++

	}

	fmt.Println(counts)
}
	
