package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Book maps 1:1 to the books table
type Book struct {
	ID            uint      `json:"id"             gorm:"primaryKey"`
	Title         string    `json:"title"`
	Author        string    `json:"author"`
	Genre         string    `json:"genre"`
	Description   string    `json:"description"`
	PublishedYear int       `json:"published_year"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// separate from Book so clients can't set ID or timestamps themselves
type createBookRequest struct {
	Title         string `json:"title"`
	Author        string `json:"author"`
	Genre         string `json:"genre"`
	Description   string `json:"description"`
	PublishedYear int    `json:"published_year"`
}

// pointers so we can tell "not sent" from "sent as empty"
type updateBookRequest struct {
	Title         *string `json:"title"`
	Author        *string `json:"author"`
	Genre         *string `json:"genre"`
	Description   *string `json:"description"`
	PublishedYear *int    `json:"published_year"`
}

func main() {
	_ = godotenv.Load() // fine if .env doesn't exist

	db, err := connectDatabase()
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}

	if err := db.AutoMigrate(&Book{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	if err := seedBooks(db); err != nil {
		log.Fatalf("seed: %v", err)
	}

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// POST /books — create
	e.POST("/books", func(c echo.Context) error {
		var req createBookRequest
		if err := c.Bind(&req); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid body")
		}
		if req.Title == "" || req.Author == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "title and author required")
		}

		book := Book{
			Title:         req.Title,
			Author:        req.Author,
			Genre:         req.Genre,
			Description:   req.Description,
			PublishedYear: req.PublishedYear,
		}
		if err := db.Create(&book).Error; err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to create book")
		}
		return c.JSON(http.StatusCreated, book)
	})

	// GET /books — list all, newest first
	e.GET("/books", func(c echo.Context) error {
		var books []Book
		if err := db.Order("created_at desc").Find(&books).Error; err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to fetch books")
		}
		return c.JSON(http.StatusOK, books)
	})

	// GET /books/:id — single book
	e.GET("/books/:id", func(c echo.Context) error {
		var book Book
		res := db.First(&book, c.Param("id"))
		if res.Error == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "book not found")
		}
		if res.Error != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "db error")
		}
		return c.JSON(http.StatusOK, book)
	})

	// PUT /books/:id — partial update
	e.PUT("/books/:id", func(c echo.Context) error {
		var book Book
		res := db.First(&book, c.Param("id"))
		if res.Error == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "book not found")
		}
		if res.Error != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "db error")
		}

		var req updateBookRequest
		if err := c.Bind(&req); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid body")
		}

		// only update what was actually sent
		if req.Title != nil {
			book.Title = *req.Title
		}
		if req.Author != nil {
			book.Author = *req.Author
		}
		if req.Genre != nil {
			book.Genre = *req.Genre
		}
		if req.Description != nil {
			book.Description = *req.Description
		}
		if req.PublishedYear != nil {
			book.PublishedYear = *req.PublishedYear
		}

		if err := db.Save(&book).Error; err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to update book")
		}
		return c.JSON(http.StatusOK, book)
	})

	// DELETE /books/:id
	e.DELETE("/books/:id", func(c echo.Context) error {
		var book Book
		res := db.First(&book, c.Param("id"))
		if res.Error == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "book not found")
		}
		if res.Error != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "db error")
		}
		if err := db.Delete(&book).Error; err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete book")
		}
		return c.NoContent(http.StatusNoContent)
	})

	port := getEnv("APP_PORT", "8080")
	log.Printf("listening on :%s", port)
	if err := e.Start(":" + port); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

func connectDatabase() (*gorm.DB, error) {
	dsn := "host=" + getEnv("DB_HOST", "127.0.0.1") +
		" user=" + getEnv("DB_USER", "hello_echo_user") +
		" password=" + getEnv("DB_PASSWORD", "EchoGorm_2026!Hello") +
		" dbname=" + getEnv("DB_NAME", "hello_echo_db") +
		" port=" + getEnv("DB_PORT", "5432") +
		" sslmode=disable TimeZone=UTC"

	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

// seed a few books so the db isn't empty on first run
func seedBooks(db *gorm.DB) error {
	var count int64
	db.Model(&Book{}).Count(&count)
	if count > 0 {
		return nil
	}

	books := []Book{
		{Title: "The Pragmatic Programmer", Author: "Andrew Hunt & David Thomas", Genre: "Technology", Description: "A classic guide to writing better software and being a better developer.", PublishedYear: 1999},
		{Title: "Clean Code", Author: "Robert C. Martin", Genre: "Technology", Description: "Practical advice on writing code that's easy to read and maintain.", PublishedYear: 2008},
		{Title: "Dune", Author: "Frank Herbert", Genre: "Science Fiction", Description: "An epic tale of politics, religion, and survival on a desert planet.", PublishedYear: 1965},
	}
	return db.Create(&books).Error
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
