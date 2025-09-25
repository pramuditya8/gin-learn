package main

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "postgres"
	dbname   = "bioskop_db"
)

var (
	db  *sql.DB
	err error
)

type Bioskop struct {
	ID     int     `json:"id"`
	Nama   string  `json:"nama" binding:"required"`
	Lokasi string  `json:"lokasi" binding:"required"`
	Rating float64 `json:"rating"`
}

func getBioskop(c *gin.Context) {
	sqlStatement := `SELECT id, nama, lokasi, rating FROM bioskop`
	rows, err := db.Query(sqlStatement)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve bioskop data"})
		return
	}
	defer rows.Close()

	var listBioskop []Bioskop
	for rows.Next() {
		var bioskop Bioskop
		if err := rows.Scan(&bioskop.ID, &bioskop.Nama, &bioskop.Lokasi, &bioskop.Rating); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve bioskop data"})
			return
		}
		listBioskop = append(listBioskop, bioskop)
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve bioskop data"})
		return
	}

	c.JSON(http.StatusOK, listBioskop)
}

func getBioskopByID(c *gin.Context) {
	id := c.Param("id")

	sqlStatement := `SELECT id, nama, lokasi, rating FROM bioskop WHERE id = $1`
	var bioskop Bioskop
	err := db.QueryRow(sqlStatement, id).Scan(&bioskop.ID, &bioskop.Nama, &bioskop.Lokasi, &bioskop.Rating)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Bioskop not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve bioskop data"})
		return
	}

	c.JSON(http.StatusOK, bioskop)
}

func updateBioskop(c *gin.Context) {
	id := c.Param("id")

	var bioskop Bioskop
	if err := c.ShouldBindJSON(&bioskop); err != nil {
		if bioskop.Nama == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Nama cannot be empty"})
			return
		}
		if bioskop.Lokasi == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Lokasi cannot be empty"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sqlStatement := `UPDATE bioskop SET nama = $1, lokasi = $2, rating = $3 WHERE id = $4`
	result, err := db.Exec(sqlStatement, bioskop.Nama, bioskop.Lokasi, bioskop.Rating, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update bioskop data"})
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Bioskop not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Bioskop updated successfully"})
}

func deleteBioskop(c *gin.Context) {
	id := c.Param("id")

	sqlStatement := `DELETE FROM bioskop WHERE id = $1`
	result, err := db.Exec(sqlStatement, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete bioskop data"})
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get affected rows"})
		return
	}

	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Bioskop not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Bioskop deleted successfully"})
}

func createBioskop(c *gin.Context) {
	var bioskop Bioskop

	if err := c.ShouldBindJSON(&bioskop); err != nil {
		if bioskop.Nama == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Nama cannot be empty."})
			return
		}
		if bioskop.Lokasi == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Lokasi cannot be empty."})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var id int
	err := db.QueryRow(`SELECT COUNT(*) FROM bioskop`).Scan(&id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count bioskop data."})
		return
	}
	if id == 0 {
		id = 1
	} else {
		id = id + 1
	}

	sqlStatement := `INSERT INTO bioskop (id, nama, lokasi, rating) VALUES ($1, $2, $3, $4) Returning *`

	err = db.QueryRow(sqlStatement, id, bioskop.Nama, bioskop.Lokasi, bioskop.Rating).
		Scan(&id, &bioskop.Nama, &bioskop.Lokasi, &bioskop.Rating)

	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusCreated, Bioskop{id, bioskop.Nama, bioskop.Lokasi, bioskop.Rating})
}

func main() {
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s "+
		"password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println("Successfully connected to database!")

	router := gin.Default()

	router.GET("/bioskop", getBioskop)
	router.GET("/bioskop/:id", getBioskopByID)
	router.POST("/bioskop", createBioskop)
	router.PUT("/bioskop/:id", updateBioskop)
	router.DELETE("/bioskop/:id", deleteBioskop)

	router.Run(":8080")
}
