package main

import "fmt"

func show(sk [3]string) {
	fmt.Println("show: %#v\n", sk)
	sk[2] = "ruby"
}

func main() {
	skills := [3]string{"js", "go", "python"}
	show(skills)

	var xs [3]string
	show(xs)

	genres := [...]string{"Action", "Adventure", "Fantasy", "Sci-Fi"} // [...] ระบุว่าจำนวน arrey คึือ เท่ากับจำนวนค่าที่ใส่ใน {} เราจะได้ไม่ต้องมากำหนดตายตัวกรณมีค่าเพิ่มเข้ามา
	fmt.Println(len(genres))
	fmt.Println("genres[0]:", genres[0])
	fmt.Println("genres[1]:", genres[1])
	fmt.Println("genres[2]:", genres[2])
	fmt.Println("genres[3]:", genres[3])

}
