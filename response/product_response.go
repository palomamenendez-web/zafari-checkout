package response

type ProductResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Price    string `json:"price"`
	Currency string `json:"currency"`
	Merchant string `json:"merchant"`
	Image    string `json:"image"`
}

type ProductListResponse struct {
	Products []ProductResponse `json:"products"`
}
