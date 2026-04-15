package main

/* ถ้าต้องการ import module จากไฟล์อื่นๆมาใช้งาน จะไมาสามารถวาง url git ได้เลย
จะต้อง ทำการรัน go mod init และตจามด้วย path git ของเราเอง ชื่ออะไรก็ได้ ก่อนเสมอ เพื่อให้มี module (init = initiate = สร้าง)
นั้นถูกสรา้งขึ้นมาใน project ของเรา และ รัน go mod tidy เพื่อทำการ download module ลงมาที่โปรเจคของเรา

*/
import (
	"database/sql"
	"log"
	"net/http"
	"strconv"

	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"

	//"github.com/labstack/echo/v4"
	//"github.com/labstack/echo/v4/middleware"
	_ "github.com/proullon/ramsql/driver"
)

type Movie struct {
	ID          int64   `json:"id"`
	ImdbID      string  `json:"imdbID"`
	Title       string  `json:"title"`
	Year        int     `json:"year"`
	Rating      float32 `json:"rating"`
	IsSuperHero bool    `json:"isSuperHero"`
}

func getAllMoviesHandler(c echo.Context) error {
	mvs := []Movie{}
	y := c.QueryParam("year")

	if y == "" {
		rows, err := db.Query(`SELECT id, imdbID, title, year, rating, isSuperHero
		FROM goimdb`)
		if err != nil {
			log.Fatal("query error", err)
		}
		defer rows.Close()

		for rows.Next() { //row.Next() จะทำการวน loop  ทุก row ใน database
			var m Movie
			if err := rows.Scan(&m.ID, &m.ImdbID, &m.Title, &m.Year, &m.Rating, &m.IsSuperHero); err != nil {
				return c.JSON(http.StatusInternalServerError, "scan:"+err.Error())
			}
			mvs = append(mvs, m)
		}

		if err := rows.Err(); err != nil {
			return c.JSON(http.StatusInternalServerError, err.Error())
		}

		return c.JSON(http.StatusOK, mvs)
	}

	year, err := strconv.Atoi(y)
	if err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	rows, err := db.Query(`SELECT id, imdbID, title, year, rating, isSuperHero
	FROM goimdb
	WHERE year = ?`, year)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
	defer rows.Close()

	for rows.Next() {
		var m Movie
		if err := rows.Scan(&m.ID, &m.ImdbID, &m.Title, &m.Year, &m.Rating, &m.IsSuperHero); err != nil {
			return c.JSON(http.StatusInternalServerError, err.Error())
		}
		mvs = append(mvs, m)
	}

	if err := rows.Err(); err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, mvs)
}

func getMoviesByIdHandler(c echo.Context) error {
	imdbID := c.Param("imdbID")

	// ทำการ seelct data ที่อยู่ใน databases ขึ้นมาดู
	row := db.QueryRow(`SELECT id, imdbID, title, year, rating, isSuperHero 
	FROM goimdb WHERE imdbID=?`, imdbID)
	m := Movie{}
	err := row.Scan(&m.ID, &m.ImdbID, &m.Title, &m.Year, &m.Rating, &m.IsSuperHero)
	switch err {
	case nil:
		return c.JSON(http.StatusOK, m)
	case sql.ErrNoRows:
		return c.JSON(http.StatusNotFound, map[string]string{"message!": "not found"})
	default:
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
}

func createMoviesHandler(c echo.Context) error {
	m := &Movie{}

	if err := c.Bind(m); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}
	// สั่ง insert SQL ผ่านตัวแปร stmt
	stmt, err := db.Prepare(`
	INSERT INTO goimdb(imdbID, title, year, rating, isSuperHero) 
	VALUES (?, ?, ?, ?, ?);`) // ? ? ใน go คือการรอให้เรา input data เข้าไป
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
	defer stmt.Close()

	r, err := stmt.Exec(m.ImdbID, m.Title, m.Year, m.Rating, m.IsSuperHero)
	if err != nil {
		if err.Error() == "UNIQUE constraint violation" {
			return c.JSON(http.StatusConflict, "movie already exists")
		}
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	id, _ := r.LastInsertId() // id primarykey ล่าสุดที่เราทำการ insert เข้าไปที่ databases
	m.ID = id
	return c.JSON(http.StatusCreated, m)
}

func putRatingMoviesHandler(c echo.Context) error {
	mm := &Movie{}

	if err := c.Bind(mm); err != nil {
		log.Println("Bind error:", err)
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	stmt, err := db.Prepare(`UPDATE goimdb SET rating = ? WHERE imdbid = ?;`)
	if err != nil {
		log.Println("SQL Prepare error:", err)
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
	defer stmt.Close()

	result, err := stmt.Exec(mm.Rating, mm.ImdbID)
	if err != nil {
		log.Println("SQL Exec error:", err)
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, result)
}

var db *sql.DB

func conn() {
	var err error
	db, err = sql.Open("ramsql", "goimdb")
	if err != nil {
		log.Fatal(err)
	}
	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	conn()

	createTb := `
	CREATE TABLE IF NOT EXISTS goimdb (
	id INT AUTO_INCREMENT,
	imdbID TEXT NOT NULL UNIQUE,
	title TEXT NOT NULL,
	year INT NOT NULL,
	rating FLOAT NOT NULL,
	isSuperHero BOOLEAN NOT NULL,
	PRIMARY KEY (id)
	);
	`
	if _, err := db.Exec(createTb); err != nil {
		log.Fatal("create table error", err)
	}

	e := echo.New()
	e.Use(middleware.Logger())

	e.GET("/movies", getAllMoviesHandler)
	e.GET("/movies/:imdbID", getMoviesByIdHandler)

	e.POST("/movies", createMoviesHandler)
	e.PUT("/movies", putRatingMoviesHandler)

	port := "2565"
	log.Println("starting... port:", port)

	log.Fatal(e.Start(":" + port))
}
