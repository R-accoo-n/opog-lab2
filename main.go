package main

import "fmt"

func main() {
	laptops := Category{Name: "Laptops", Tax: 20}
	smartphones := Category{Name: "Smartphones", Tax: 15}
	accessories := Category{Name: "Accessories", Tax: 10}

	products := []Product{
		{ID: 1, Name: "MacBook Air M3", Category: laptops, Price: 5200},
		{ID: 2, Name: "Lenovo Legion 5", Category: laptops, Price: 6100},
		{ID: 3, Name: "iPhone 15", Category: smartphones, Price: 4300},
		{ID: 4, Name: "Samsung Galaxy S24", Category: smartphones, Price: 3900},
		{ID: 5, Name: "Logitech MX Master 3S", Category: accessories, Price: 450},
		{ID: 6, Name: "Sony WH-1000XM5", Category: accessories, Price: 1700},
	}

	product, err := FindMostExpensiveByCategory(products, "Laptops")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	finalPrice, _ := product.FinalPrice()
	fmt.Printf("Most expensive product: %s, final price: %.2f\n", product.Name, finalPrice)
}
