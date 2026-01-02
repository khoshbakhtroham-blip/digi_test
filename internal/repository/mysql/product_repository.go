package mysql

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
	"github.com/khoshbakhtroham-blip/digi_test/internal/domain"
)

type ProductRepositoryMySQL struct {
	db *sql.DB
}

func NewProductRepositoryMySQL(db *sql.DB) *ProductRepositoryMySQL {
	return &ProductRepositoryMySQL{db: db}
}

func (r *ProductRepositoryMySQL) GetAllProducts() ([]domain.Product, error) {

	query := "SELECT * FROM products"

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	products := []domain.Product{}

	for rows.Next() {
		var product domain.Product

		err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Created_at)

		if err != nil {
			return nil, err
		}

		products = append(products, product)

	}

	return products, nil
}

func (r *ProductRepositoryMySQL) GetProductByID(id int64) (*domain.Product, error) {

	query := "SELECT * FROM products WHERE id=? "

	var product domain.Product

	err := r.db.QueryRow(query, id).Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Created_at)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &product, nil
}

func (r *ProductRepositoryMySQL) CreateProduct(product *domain.Product) error {

	query := "INSERT INTO products (name, description, price) VALUES (?, ?, ?)"

	result, err := r.db.Exec(query, product.Name, product.Description, product.Price)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()

	if err != nil {
		return err
	}

	product.ID = int(id)
	return nil
}
