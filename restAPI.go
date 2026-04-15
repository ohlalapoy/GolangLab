package main

import (
	"fmt"
	"log"
	"net/http"
)

func moviesHandler(w http.ResponseWriter, req *http.Request) {
	// เมื่อมี Request วิ่งเข้ามาจะทำการ print ออกมาให้เราเห้นที่หน้าเว็บ
	method := req.Method
	fmt.Fprintf(w, "Hello %s movies", method)
}

func main() {

	http.HandlerFunc("/Movies", moviesHandler) // ถ้ามีของเข้ามาที่ path localhost:2565/movies
	err := http.ListenAndServe("localhost:2565", nil)
	log.Fatal(err)
}
