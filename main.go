package main

import (
	"fmt"
	"math"
	function
)

var msg3 = "This is my first var"

// ใช้ได้ทุก {} เพราะเป็นตัวแปรของทั้ง package
// และ go ถ้าประกาศตัวแปรแล้วต้องใช้ ถ้าไม่ใช้ตัวแปรที่ทำการประกาศจะ failed

func main() {
	/* var msg = "Hello thanarat"
	// ใส่ := ไม่จำเป็นต้องประกาศว่าเป้น var แลไม่สามารถใช้นอก function ได้
	// ถ้านอก function ต้องเป็น var msg =
	// และการประกาศตัวแปรจะอยู่ภายใต้ปีกกาเท่านั้น นอกปีกกาอื่นๆจะเรียกไม่ได้ต้องประกาศใหม่
	msg2 := "Hello World"
	fmt.Println(msg)
	fmt.Println(msg2)
	fmt.Println("my message: ", msg) //สั่งปริ้นท์ข้อความ แล้วตามด้วย ตัวแปรที่เราประกาศ */
	msg := "Hello Thanarat"
	age := 28
	price, check := 22.52, false // map var พร้อมกันได้เลย จะ assign ค่าตามลำดับ เช่น price 22.52 and check = false
	fmt.Println("msg is :", msg)
	fmt.Println("Her age is :", age)
	fmt.Println("Price : ", price)
	fmt.Println("check is :", check)

	if age == 25 {
		fmt.Println("Her age is", age)
	} else {
		fmt.Println("Her age is undefined")
	}
	a := 100
	if v := math.Pow(10, 3); a > 100 {
		fmt.Println("This number is > 100")
	} else {
		fmt.Println("the number is :", v)
	}

	// ใช้ Switch แทนการใช้ If/else
	switch {
	case age < 10:
		fmt.Println("She is a girl !!!")
		fallthrough // ให้ตกลงไปทำเคสข้างล่างด้วย จะไม่ข้ามไปถ้า true
	case age > 10 && age < 18: // หรือจะเขียนแบบ case 10,11,12,13,14,16,17 ถ้าตกในเคสนี้ Print ออกมาได้เลย
		fmt.Println("This is Teen !!!")
	case age >= 18:
		fmt.Println("She is now Adult !! Let's celebreate ")
	default:
		fmt.Println("she is Vampire :)")
	}


	function.add(1.00,2.5)
}
