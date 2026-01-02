package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"

	httpHandler "github.com/khoshbakhtroham-blip/digi_test/internal/handler/http"
	mysqlRepo "github.com/khoshbakhtroham-blip/digi_test/internal/repository/mysql"
	"github.com/khoshbakhtroham-blip/digi_test/internal/service"
)

func main() {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	productRepo := mysqlRepo.NewProductRepositoryMySQL(db)

	productService := service.NewProductService(productRepo)

	productHandler := httpHandler.NewProductHandler(productService)

	r := gin.Default()

	r.GET("/products", productHandler.GetAllProducts)
	r.GET("/products/:id", productHandler.GetProductById)
	r.POST("/products", productHandler.CreateProduct)

	r.Run(":8080")
}
