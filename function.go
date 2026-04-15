package main

import (
	"fmt"
	"math"
)

func add(x float64, y float64) float64 { // ให้ return เป็น int กลับมา
	fmt.Println("X is", x, "Y is", y)
	c := x + y
	return c // คืนค่ากลับมาให้เป็นค่าที่บวกกัน return ต้องมีค่ามารับ ในที่นี้เราใส่ค่าส Return ลงไปที่ c or use return x + y
}

func sqr(x float64, y float64) float64 {
	return float64(math.Sqrt(x + y))
}

func main() {

	v := add(10.12, 10.11) // เราสามารถโยนค่า function ไปอีก function นึงได้ถ้า function นั้นๆ มี signature ที่ตรงกัน คำว่า signature ตรงกันคือ datatype ทั้ง input & return ต้องเหมือนกันเป๊ะๆ
	fmt.Println("add Function resuls is: ", v)

	z := add(sqr(v, 10.12), 10.33) //ใส่ parameter ที่ input ใน function ให้ครบ
	fmt.Println("z values is :", z)

	switch {
	case z < 15:
		fmt.Println("z value is less than 15: ", z)
	//	fallthrough
	case z == 15:
		fmt.Println("z value is 15: ", z)
	default:
		fmt.Println("z value greater than 15: ", z)
	}

}
