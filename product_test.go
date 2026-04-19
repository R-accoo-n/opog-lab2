package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinalPrice(t *testing.T) {
	tests := []struct {
		name     string
		product  Product
		expected float64
		wantErr  bool
	}{
		{
			name: "success standard price",
			product: Product{
				ID:   1,
				Name: "Laptop",
				Category: Category{
					Name: "Laptops",
					Tax:  20,
				},
				Price: 1000,
			},
			expected: 1200,
			wantErr:  false,
		},
		{
			name: "edge zero price",
			product: Product{
				ID:   2,
				Name: "Free item",
				Category: Category{
					Name: "Accessories",
					Tax:  10,
				},
				Price: 0,
			},
			expected: 0,
			wantErr:  false,
		},
		{
			name: "fail negative price",
			product: Product{
				ID:   3,
				Name: "Broken item",
				Category: Category{
					Name: "Accessories",
					Tax:  10,
				},
				Price: -100,
			},
			expected: 0,
			wantErr:  true,
		},
		{
			name: "fail negative tax",
			product: Product{
				ID:   4,
				Name: "Phone",
				Category: Category{
					Name: "Smartphones",
					Tax:  -5,
				},
				Price: 1000,
			},
			expected: 0,
			wantErr:  true,
		},
		{
			name: "edge very large number",
			product: Product{
				ID:   5,
				Name: "Server",
				Category: Category{
					Name: "Enterprise",
					Tax:  25,
				},
				Price: 1000000,
			},
			expected: 1250000,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.product.FinalPrice()

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.expected, result)
		})
	}
}

func TestFindMostExpensiveByCategory(t *testing.T) {
	laptops := Category{Name: "Laptops", Tax: 20}
	smartphones := Category{Name: "Smartphones", Tax: 15}
	accessories := Category{Name: "Accessories", Tax: 10}

	products := []Product{
		{ID: 1, Name: "MacBook Air M3", Category: laptops, Price: 5200},
		{ID: 2, Name: "Lenovo Legion 5", Category: laptops, Price: 6100},
		{ID: 3, Name: "iPhone 15", Category: smartphones, Price: 4300},
		{ID: 4, Name: "Samsung Galaxy S24", Category: smartphones, Price: 3900},
		{ID: 5, Name: "Mouse", Category: accessories, Price: 450},
	}

	tests := []struct {
		name        string
		products    []Product
		category    string
		expectedID  int
		expectError bool
	}{
		{
			name:        "success laptops",
			products:    products,
			category:    "Laptops",
			expectedID:  2,
			expectError: false,
		},
		{
			name:        "success smartphones",
			products:    products,
			category:    "Smartphones",
			expectedID:  3,
			expectError: false,
		},
		{
			name:        "fail empty product list",
			products:    []Product{},
			category:    "Laptops",
			expectedID:  0,
			expectError: true,
		},
		{
			name:        "fail empty category",
			products:    products,
			category:    "",
			expectedID:  0,
			expectError: true,
		},
		{
			name:        "fail category not found",
			products:    products,
			category:    "TVs",
			expectedID:  0,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := FindMostExpensiveByCategory(tt.products, tt.category)

			if tt.expectError {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.expectedID, result.ID)
		})
	}
}
