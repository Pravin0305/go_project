package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"gorm.io/gorm"

	"prepaid-billing/internal/dto"
)

type ConsumptionDetailsService struct {
	db *gorm.DB
}

func NewConsumptionDetailsService(db *gorm.DB) *ConsumptionDetailsService {
	return &ConsumptionDetailsService{db: db}
}

type consumptionDetailsRowDB struct {
	MeterNumber  string
	ConsumerName string
	Consumption  float64
	Amount       float64
	DateTime     time.Time
}

func (s *ConsumptionDetailsService) List(ctx context.Context, page, limit int) (*dto.ConsumptionDetailsResponse, error) {
	if limit <= 0 || limit > 200 {
		limit = 10
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	// Count debit txns created from ls_data.
	var total int64
	countSQL := `
		select count(*)
		from transactions t
		where t.type = 'debit'
		  and (t.meta->>'source') = 'ls_data'
	`
	if err := s.db.WithContext(ctx).Raw(countSQL).Scan(&total).Error; err != nil {
		return nil, err
	}

	// Query rows with joins:
	// transactions.meta->>'ls_id' -> ls_data.id -> ls_data.meter_id (int) -> meters.id -> meters.meter_id + consumers.name
	querySQL := `
		select
			coalesce(m.meter_id,'') as meter_number,
			coalesce(c.name,'') as consumer_name,
			coalesce(t.units,0) as consumption,
			coalesce(t.amount,0) as amount,
			ls.interval_date_time as date_time
		from transactions t
		join ls_data ls on ls.id = nullif(t.meta->>'ls_id','')::bigint
		join meters m on m.id = ls.meter_id
		join consumers c on c.id = t.consumer_id
		where t.type = 'debit'
		  and (t.meta->>'source') = 'ls_data'
		order by ls.interval_date_time desc
		limit ? offset ?
	`
	var rows []consumptionDetailsRowDB
	if err := s.db.WithContext(ctx).Raw(querySQL, limit, offset).Scan(&rows).Error; err != nil {
		return nil, err
	}

	out := &dto.ConsumptionDetailsResponse{
		Data: make([]dto.ConsumptionDetailsRow, 0, len(rows)),
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}
	for i, r := range rows {
		out.Data = append(out.Data, dto.ConsumptionDetailsRow{
			SNo:          int64(offset + i + 1),
			MeterNumber:  r.MeterNumber,
			ConsumerName: r.ConsumerName,
			Consumption:  r.Consumption,
			Amount:       r.Amount,
			DateTime:     r.DateTime.UTC().Format(time.RFC3339),
		})
	}

	out.Pagination.CurrentPage = page
	out.Pagination.TotalPages = totalPages
	out.Pagination.TotalCount = int(total)
	out.Pagination.Limit = limit
	out.Pagination.HasNextPage = page < totalPages
	out.Pagination.HasPrevPage = page > 1

	// Safety: if page is out of range, return empty with correct pagination.
	if page > totalPages && total > 0 {
		out.Data = []dto.ConsumptionDetailsRow{}
	}

	// Guard against weird NaNs
	for i := range out.Data {
		if math.IsNaN(out.Data[i].Consumption) || math.IsInf(out.Data[i].Consumption, 0) {
			out.Data[i].Consumption = 0
		}
		if math.IsNaN(out.Data[i].Amount) || math.IsInf(out.Data[i].Amount, 0) {
			out.Data[i].Amount = 0
		}
	}

	if out.Pagination.CurrentPage < 1 {
		return nil, fmt.Errorf("invalid pagination")
	}

	return out, nil
}

