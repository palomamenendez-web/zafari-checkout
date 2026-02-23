package data

type Product struct {
	ID       string
	Name     string
	Price    string
	Currency string
	Merchant string
	Image    string
}

var Products = []Product{
	{
		ID:       "prod-001",
		Name:     "Afrobeats Vinyl Record",
		Price:    "4500",
		Currency: "NGN",
		Merchant: "Lagos Music Co",
		Image:    "vinyl",
	},
	{
		ID:       "prod-002",
		Name:     "Safari Binoculars",
		Price:    "8500",
		Currency: "KES",
		Merchant: "Nairobi Outdoors",
		Image:    "binoculars",
	},
	{
		ID:       "prod-003",
		Name:     "Kente Cloth Bundle",
		Price:    "250",
		Currency: "GHS",
		Merchant: "Accra Textiles",
		Image:    "cloth",
	},
	{
		ID:       "prod-004",
		Name:     "Rooibos Tea Collection",
		Price:    "349.99",
		Currency: "ZAR",
		Merchant: "Cape Town Teas",
		Image:    "tea",
	},
	{
		ID:       "prod-005",
		Name:     "Wireless Earbuds Pro",
		Price:    "79.99",
		Currency: "USD",
		Merchant: "TechGlobal",
		Image:    "earbuds",
	},
	{
		ID:       "prod-006",
		Name:     "Leather Journal",
		Price:    "34.50",
		Currency: "EUR",
		Merchant: "EuroGoods",
		Image:    "journal",
	},
	{
		ID:       "prod-007",
		Name:     "Gaming Laptop",
		Price:    "450000",
		Currency: "NGN",
		Merchant: "TechNG Electronics",
		Image:    "laptop",
	},
}
