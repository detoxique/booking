package model

type Booking struct {
	ID               string  `json:"id"`
	SlotID           string  `json:"slotId"`
	UserID           string  `json:"userId"`
	Status           string  `json:"status"`
	CreatedAt        string  `json:"createdAt"`
	PaymentExpiresAt *string `json:"paymentExpiresAt,omitempty"`
	RoomID           string  `json:"roomId,omitempty"`
	StartsAt         string  `json:"startsAt,omitempty"`
	EndsAt           string  `json:"endsAt,omitempty"`
	PriceKopecks     int     `json:"priceKopecks,omitempty"`
}
