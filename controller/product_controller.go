package controller

import (
	"net/http"
	"strconv"
	"strings"
	"github.com/gin-gonic/gin"
	"go-api/model"
	"go-api/usecase"
)

const (
	PRODUCTS_NOT_FOUND = "Products not found"
	ID_INVALID         = "Invalid ID"
	PRODUCT_NOT_FOUND  = "Product not found" 
	PRODUCT_CREATED    = "Product created successfully"
)

type ProductController struct {
	uc usecase.ProductUsecase
}

func NewProductController(u usecase.ProductUsecase) *ProductController {
	return &ProductController{uc: u}
}

func (p *ProductController) GetProducts(ctx *gin.Context) {
	products, err := p.uc.GetProducts()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": PRODUCTS_NOT_FOUND})
		return
	}

	ctx.JSON(http.StatusOK, products)
}

func (p *ProductController) CreateProduct(ctx *gin.Context) {
	var product model.Products
	if err := ctx.BindJSON(&product)
	
	err != nil {
		ctx.JSON(http.StatusBadRequest, err)
		return
	}

	insertedProduct, err := p.uc.CreateProduct(product)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"product": insertedProduct, "message": PRODUCT_CREATED})
}

func (p *ProductController) GetProduct(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": ID_INVALID})
		return
	}

	product, err := p.uc.GetProduct(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": PRODUCT_NOT_FOUND})
		return
	}

	ctx.JSON(http.StatusOK, product)
}

func (p *ProductController) UpdateProduct(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": ID_INVALID})
		return
	}

	var product model.Products
	if err := ctx.BindJSON(&product); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	updatedProduct, err := p.uc.UpdateProduct(id, product)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update product"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"product": updatedProduct, "message": "Product updated successfully"})
}

func (p *ProductController) DeleteProduct(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": ID_INVALID})
		return
	}

	err = p.uc.DeleteProduct(id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			ctx.JSON(http.StatusNotFound, gin.H{"error": PRODUCT_NOT_FOUND})
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete product"})
		}
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Product deleted successfully"})
}