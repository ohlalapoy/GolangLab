package main

import "fmt"

func main() {
	var price int = 999
	var addr *int = &price // addr will show location of price

	v := *addr // give me the value of this location !! which is 999 pointerr จะทำการ copy ค่าเหล่านั้นไปใช้

	fmt.Println(price, addr)
	fmt.Println(v)
}
