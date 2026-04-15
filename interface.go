package main

import "fmt"

type promotion interface {
	//ใส่ข้อตกลงว่าจะใช้ method อะไรบ้าง ถึงใช้ inetrface promotion ได้
	discount() int
}

func sale(val promotion) {
	//ค่า val เป้นอะไรก็ได้ที่รับมา แต่จะใช้ได้ไหมขึ้นกับเงื่อนไขใน Fucntion
	fmt.Println("Sale: ", val)
}

type course struct{}

func (c course) discount() int {
	return 699
}

func main() {

	//interface คืิอส่วนหนึ่งของการประกาศค่าตัวแปลโโยไม่สนใจ type ว่าเป็น int,string,float เวลารับค่ามา สามารถรับมาได้ทั้งหมด
	// v := 12.458
	v := course{}
	sale(v) //ถ้ารัน sale fucntion จะ failed เพราะ sale ไม่ได้มี method ที่เป็นเงื่อนไขของ interface promotion

}
