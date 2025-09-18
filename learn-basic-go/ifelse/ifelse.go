package ifelse

import "fmt" 

func IfElseExample() {  
    //Declare an integer variable and store any value of your choice
var num int = -1
   
    // Use conditional statements to check if the number is positive, negative, or zero

if num > 0 {
  fmt.Println(num,"is positive")
  } else if num == 0 {
    fmt.Println(num,"is zero")
    } else {
      fmt.Println(num,"is negative")
      }
}
