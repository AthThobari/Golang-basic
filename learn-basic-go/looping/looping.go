package looping

import "fmt"

func Looping() {
for i := 1; i <= 5; i++ {
fmt.Println("Count:", i)
}

i2 := 1
for i2 <= 5 {
fmt.Println("Count:", i2)
i2++
}

numbers := []int{10, 20, 30, 40}
for index, value := range numbers {
fmt.Printf("Index: %d, Value: %d\n", index, value)
}

}
