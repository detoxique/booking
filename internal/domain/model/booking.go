package model

type Booking struct {
	ID        string `json:"id"`
	SlotID    string `json:"slotId"`
	UserID    string `json:"userId"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
}
