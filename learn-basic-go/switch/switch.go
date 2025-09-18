package switchExample

import "fmt"

func Switch() {
var day = "Monday"
switch day {
case "Monday":
   fmt.Println("Start of the week!")
case "Friday":
   fmt.Println("Almost weekend!")
default:
   fmt.Println("It's just another day.")
}
}
