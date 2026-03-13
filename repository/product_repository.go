package repository

import "database/sql"
import (
	"fmt"
	"go-api/model"
)

type ProductRepository struct {
	connection *sql.DB
}

func NewProductRepository(connection *sql.DB) ProductRepository {
	return ProductRepository{
		connection: connection,
	}
}

func (pr *ProductRepository) GetProducts() ([]model.Products, error) {
	
	query := "SELECT id, name, price FROM product"
	rows, err := pr.connection.Query(query)
	if err != nil {
		fmt.Println("Error executing query:", err)
		return []model.Products{}, err
	}

	var productList []model.Products
	var productObj model.Products

	for rows.Next() {
		err := rows.Scan(
			&productObj.ID, 
			&productObj.Name,
			&productObj.Price,
		)

		if err != nil {
			fmt.Println("Error executing query:", err)
			return []model.Products{}, err
		}
		productList = append(productList, productObj)
	}

	rows.Close()

	return productList, nil
}

func (pr *ProductRepository) CreateProduct(product model.Products) (int, error) {

	var id int
	query := "INSERT INTO product (name, price) VALUES ($1, $2) RETURNING id"

	err := pr.connection.QueryRow(query, product.Name, product.Price).Scan(&id)
	if err != nil {
		fmt.Println(err)
		return 0, err
	}

	return id, nil
}

func (pr *ProductRepository) GetProduct(id int) (model.Products, error) {
	query := "SELECT id, name, price FROM product WHERE id = $1"
	var product model.Products
	err := pr.connection.QueryRow(query, id).Scan(&product.ID, &product.Name, &product.Price)
	if err != nil {
		return model.Products{}, err
	}
	return product, nil
}

func (pr *ProductRepository) UpdateProduct(id int, product model.Products) (model.Products, error) {
	query := "UPDATE product SET name = $1, price = $2 WHERE id = $3"
	_, err := pr.connection.Exec(query, product.Name, product.Price, id)
	if err != nil {
		return model.Products{}, err
	}

	return product, nil
}

func (pr *ProductRepository) DeleteProduct(id int) error {
	query := "DELETE FROM product WHERE id = $1"
	result, err := pr.connection.Exec(query, id)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("product with id %d not found", id)
	}
	return nil
}






