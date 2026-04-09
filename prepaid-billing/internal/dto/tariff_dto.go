package dto

type TariffSlabDTO struct {
	MinUnits float64  `json:"min_units"`
	MaxUnits *float64 `json:"max_units"`
	Rate     float64  `json:"rate"`
}

type UpsertTariffRequest struct {
	Location string        `json:"location"` // optional if using path param
	Slabs    []TariffSlabDTO `json:"slabs" binding:"required,min=1"`
}

type TariffResponse struct {
	Location string         `json:"location"`
	Slabs    []TariffSlabDTO `json:"slabs"`
}

