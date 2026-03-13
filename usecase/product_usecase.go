package usecase

import (
	"go-api/model"
	"go-api/repository"
)

type ProductUsecase struct {
	repository repository.ProductRepository
}

func NewProductUsecase(repo repository.ProductRepository) ProductUsecase {
	return ProductUsecase{
		repository: repo,
	}
}

func (pu *ProductUsecase) GetProducts() ([]model.Products, error) {
	return pu.repository.GetProducts()
}

func (pu *ProductUsecase) CreateProduct(product model.Products) (model.Products, error) {
	productID, err := pu.repository.CreateProduct(product)
	if err != nil {
		return model.Products{}, err
	}

	product.ID = productID
	return product, nil
}

func (pu *ProductUsecase) GetProduct(id int) (model.Products, error) {
	return pu.repository.GetProduct(id)
}

func (pu *ProductUsecase) UpdateProduct(id int, product model.Products) (model.Products, error) {
	productUpdated, err := pu.repository.UpdateProduct(id, product)
	if err != nil {
		return model.Products{}, err
	}

	productUpdated.ID = id
	return productUpdated, nil
}

func (pu *ProductUsecase) DeleteProduct(id int) error {
	return pu.repository.DeleteProduct(id)
}