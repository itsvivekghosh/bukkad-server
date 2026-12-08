package service

// ---- Types referenced by services ----

type StockReservationLine struct {
	MenuItemID   int64  `json:"menu_item_id"`
	MenuItemName string `json:"menu_item_name"`
	Quantity     int    `json:"quantity"`
}

type MenuItemDto struct {
	ID     int64   `json:"id"`
	Name   string  `json:"name"`
	Price  float64 `json:"price"`
}

type MenuSnapshot struct {
	RestaurantID int64         `json:"restaurant_id"`
	Items        []MenuItemDto `json:"items"`
}