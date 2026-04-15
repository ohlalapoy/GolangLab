package main

import "fmt"

// Workshop: struct
// กำหนด: 1. ให้นิยามโครงสร้างข้อมูล movie เพื่อเก็บ ชื่อเรื่อง(string) ปี(ตัวเลข) เรตติ้ง(ตัวเลขทศนิยม) ประเภท(slice ของ string) และ isSuperHero(bool)
// 	  2. ให้ประกาศตัวแปรเพื่อเก็บหนัง Avengers: Endgame, ปี:2019, เรตติ้ง:8.4, ประเภท:["Action", "Drama"] และ isSuperHero:true
//	  3. ให้ประกาศตัวแปรเพื่อเก็บหนัง Infinity War, ปี:2018, เรตติ้ง:8.4, ประเภท:["Action", "Sci-Fi"] และ isSuperHero:true
//	  4. ให้เก็บหนังทั้งสองเรื่องไว้ในตัวแปร mvs
// 	  5. ทำการวนลูปเพื่อแสดงผลหนังทีละเรื่อง
//
// Output:
// main.movie{title:"Avengers: Endgame", year:2019, rating:8.4, genres:[]string{"Action", "Drama"}, isSuperHero:true}
// main.movie{title:"Avengers: Infinity War", year:2018, rating:8.4, genres:[]string{"Action", "Sci-Fi"}, isSuperHero:true}

// TODO: write code below.

type movie struct {
	name        string
	year        int
	rating      float32
	genres      []string
	isSuperHero bool
}

func main() {
	mv1 := movie{
		name:        "Avengers: Endgame",
		year:        2019,
		rating:      8.4,
		genres:      []string{"Action", "Drama"},
		isSuperHero: true,
	}
	mv2 := movie{
		name:        "Avengers: Infinity War",
		year:        2018,
		rating:      8.4,
		genres:      []string{"Action", "Sci-Fi"},
		isSuperHero: true,
	}

	var mvs []movie
	mvs = append(mvs, mv1, mv2) // เอา arrey ของ mv1 mv2 มาต่อท้าวยรวมกันเป็น 1 Arrey ใหญ่ ที่ชื่อว่า mvs[]

	for _, mv := range mvs { //ให้ loop print ทุกค่าที่อยู่ใน mvs โดนการประกาศค่า mv ว่าให้เป็นค่าที่อยุ๋ใน arrey mvs
		fmt.Printf("%#v\n", mv)
	}

}
