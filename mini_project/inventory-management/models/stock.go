package models

import "time"

// Stock merepsentasikan aktivitas perubahan stock produk
type Stock struct {
	ID			int			`json:"id"`
	ProductID	int 		`json:"product_id"`
	Type		string		`json:"type"`
	Quantity	int			`json:"quantity"`
	Note		string		`json:"note"`
	CreatedAt	time.Time 	`json:"created_at"`
}