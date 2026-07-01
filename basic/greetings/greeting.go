package greeting

import (
"errors"
"fmt"
"math/rand"
)

func Greet(name string) (string, error) {
    if name == "" {return "" , errors.New("Emty Name")}
	msg := fmt.Sprintf("Hi how aboutzzzzxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx c %v", name)
	return msg , nil
}

func RandHello (name string) (string, error) {
		if name == "" {return "" , errors.New("Emty Name")}
         msg := fmt.Sprintf(randomFormat(),name)
         return msg , nil
    
}




func randomFormat() string {
		format := []string {
				"hi wrld %v", "world hello %v" , "fucku %v",
		}

return format[rand.Intn(len(format))]
}
