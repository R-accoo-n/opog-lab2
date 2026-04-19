package main

import (
	"errors"
	"strings"
)

type Category struct {
	Name string
	Tax  float64
}

type Product struct {
	ID       int
	Name     string
	Category Category
	Price    float64
}

func (p Product) FinalPrice() (float64, error) {
	if p.Price < 0 {
		return 0, errors.New("price cannot be negative")
	}
	if p.Category.Tax < 0 {
		return 0, errors.New("tax cannot be negative")
	}

	return p.Price + p.Price*p.Category.Tax/100, nil
}

func FindMostExpensiveByCategory(products []Product, categoryName string) (Product, error) {
	if len(products) == 0 {
		return Product{}, errors.New("product list is empty")
	}
	if strings.TrimSpace(categoryName) == "" {
		return Product{}, errors.New("category name is empty")
	}

	var result Product
	var maxPrice float64
	found := false

	for _, product := range products {
		if strings.EqualFold(product.Category.Name, categoryName) {
			finalPrice, err := product.FinalPrice()
			if err != nil {
				return Product{}, err
			}

			if !found || finalPrice > maxPrice {
				result = product
				maxPrice = finalPrice
				found = true
			}
		}
	}

	if !found {
		return Product{}, errors.New("category not found")
	}

	return result, nil
}
