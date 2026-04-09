package model

type TariffSlab struct {
	ID        uint64   `gorm:"column:id;primaryKey"`
	Location  string   `gorm:"column:location;size:100;not null;index:idx_loc_order,priority:1"`
	SlabOrder int      `gorm:"column:slab_order;not null;index:idx_loc_order,priority:2"`
	MinUnits  float64  `gorm:"column:min_units;type:numeric(18,4);not null"`
	MaxUnits  *float64 `gorm:"column:max_units;type:numeric(18,4)"`
	Rate      float64  `gorm:"column:rate;type:numeric(18,6);not null"`
}

func (TariffSlab) TableName() string { return "tariff_slabs" }

