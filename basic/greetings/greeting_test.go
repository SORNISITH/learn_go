package greeting

import (

"testing"
"regexp"
)


func TestGreet(t * testing.T) {

name := "dd"
want := regexp.MustCompile(`\b`+ name +`\b`)
msg ,err := Greet("dd")

if !want.MatchString(msg) || err != nil {
       t.Errorf(`Greet("dd") = %q, %v , want match for %#q, nil`, msg,err,want)
}



}
