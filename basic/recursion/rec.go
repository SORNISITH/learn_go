package recursion

import (
"fmt"
)


func Recursion (x int) {
		if (x >= 100) {
				return ;
		}
      Recursion(x + 1);
      fmt.Println(x);
}
