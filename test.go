func putRatingMoviesHandler(c echo.Context) error {
	mm := &Movie{}

	if err := c.Bind(mm); err != nil {
		log.Println("Bind error:", err)
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	stmt, err := db.Prepare(`UPDATE goimdb SET rating = ? WHERE imdbid = ?`)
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

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Println("RowsAffected error:", err)
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	if rowsAffected == 0 {
		log.Println("No rows updated for imdbID:", mm.ImdbID)
		return c.JSON(http.StatusNotFound, "No record updated")
	}

	return c.JSON(http.StatusOK, mm)
}
