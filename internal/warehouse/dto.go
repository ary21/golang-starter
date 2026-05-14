package warehouse

import "time"

type CreateWarehouseRequest struct {
	Code     string `json:"code" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Address  string `json:"address"`
	City     string `json:"city"`
	Province string `json:"province"`
	Status   string `json:"status" binding:"required,oneof=active inactive"`
}

type UpdateWarehouseRequest struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Address  string `json:"address"`
	City     string `json:"city"`
	Province string `json:"province"`
	Status   string `json:"status" binding:"omitempty,oneof=active inactive"`
}

type WarehouseResponse struct {
	ID        uint      `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Address   string    `json:"address"`
	City      string    `json:"city"`
	Province  string    `json:"province"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ToWarehouseResponse(w *Warehouse) WarehouseResponse {
	return WarehouseResponse{
		ID:        w.ID,
		Code:      w.Code,
		Name:      w.Name,
		Address:   w.Address,
		City:      w.City,
		Province:  w.Province,
		Status:    w.Status,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
	}
}

func ToWarehouseListResponse(warehouses []Warehouse) []WarehouseResponse {
	res := make([]WarehouseResponse, len(warehouses))
	for i, w := range warehouses {
		res[i] = ToWarehouseResponse(&w)
	}
	return res
}
