package model

type Room struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Capacity     int    `json:"capacity"`
	CreatedAt    string `json:"createdAt"`
	PriceKopecks int    `json:"priceKopecks"`
	Restricted   bool   `json:"restricted"`
}
