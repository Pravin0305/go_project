package service

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"prepaid-billing/internal/dto"
	"prepaid-billing/internal/model"
)

type DashboardService struct {
	db *gorm.DB
}

func NewDashboardService(db *gorm.DB) *DashboardService {
	return &DashboardService{db: db}
}

type rechargeUsageAgg struct {
	RechargeAmount float64
	RechargeCount  int64

	DebitUnits   float64
	DebitAmount  float64
	DebitCount   int64
	DistConsumers int64
	DistMeters    int64
}

func (s *DashboardService) RechargeUsageSummary(ctx context.Context, period string, dateYYYYMMDD string, tz string) (*dto.RechargeUsageSummaryResponse, error) {
	loc, err := time.LoadLocation(defaultTZ(tz))
	if err != nil {
		return nil, fmt.Errorf("invalid tz: %w", err)
	}

	startLocal, endLocal, prevStartLocal, prevEndLocal, err := buildRanges(period, dateYYYYMMDD, loc)
	if err != nil {
		return nil, err
	}

	start := startLocal.UTC()
	end := endLocal.UTC()
	prevStart := prevStartLocal.UTC()
	prevEnd := prevEndLocal.UTC()

	cur, err := s.queryAgg(ctx, start, end)
	if err != nil {
		return nil, err
	}
	prev, err := s.queryAgg(ctx, prevStart, prevEnd)
	if err != nil {
		return nil, err
	}

	out := &dto.RechargeUsageSummaryResponse{
		Period: period,
		TZ:     loc.String(),
		Range: dto.TimeRange{
			From: startLocal.Format(time.RFC3339),
			To:   endLocal.Format(time.RFC3339),
		},
		Prev: dto.TimeRange{
			From: prevStartLocal.Format(time.RFC3339),
			To:   prevEndLocal.Format(time.RFC3339),
		},
		TotalRechargeCollection: metric(cur.RechargeAmount, prev.RechargeAmount),
		TotalUnitsConsumedKwh:   metric(cur.DebitUnits, prev.DebitUnits),
		TotalAmountDeducted:     metric(cur.DebitAmount, prev.DebitAmount),
		NoOfTransactions:        countMetric(cur.DebitCount, prev.DebitCount),
		RechargesProcessed:      countMetric(cur.RechargeCount, prev.RechargeCount),
		ConsumedFromMeters:      countMetric(cur.DistMeters, prev.DistMeters),
		DeductedFromConsumers:   countMetric(cur.DistConsumers, prev.DistConsumers),
		TransactionsFromConsumers: countMetric(cur.DistConsumers, prev.DistConsumers),
	}

	return out, nil
}

func (s *DashboardService) queryAgg(ctx context.Context, fromUTC, toUTC time.Time) (*rechargeUsageAgg, error) {
	var out rechargeUsageAgg

	// Recharges (paid)
	type rechargeRow struct {
		Amount float64
		Cnt    int64
	}
	var rr rechargeRow
	if err := s.db.WithContext(ctx).
		Model(&model.Recharge{}).
		Select("coalesce(sum(amount),0) as amount, count(*) as cnt").
		Where("status = ? AND created_at >= ? AND created_at < ?", "paid", fromUTC, toUTC).
		Scan(&rr).Error; err != nil {
		return nil, err
	}
	out.RechargeAmount = rr.Amount
	out.RechargeCount = rr.Cnt

	// Debit transactions (usage)
	type debitRow struct {
		Units   float64
		Amount  float64
		Cnt     int64
		Consumers int64
	}
	var dr debitRow
	if err := s.db.WithContext(ctx).
		Model(&model.Transaction{}).
		Select("coalesce(sum(units),0) as units, coalesce(sum(amount),0) as amount, count(*) as cnt, count(distinct consumer_id) as consumers").
		Where("type = ? AND created_at >= ? AND created_at < ?", model.TransactionTypeDebit, fromUTC, toUTC).
		Scan(&dr).Error; err != nil {
		return nil, err
	}
	out.DebitUnits = dr.Units
	out.DebitAmount = dr.Amount
	out.DebitCount = dr.Cnt
	out.DistConsumers = dr.Consumers

	// Distinct meters consumed from (derived via meta->>'ls_id' join to ls_data)
	// Only debit txns created from ls_data source count.
	var meters int64
	raw := `
		select coalesce(count(distinct ls.meter_id),0) as meters
		from transactions t
		join ls_data ls on ls.id = nullif(t.meta->>'ls_id','')::bigint
		where t.type = 'debit'
		  and (t.meta->>'source') = 'ls_data'
		  and t.created_at >= ? and t.created_at < ?
	`
	if err := s.db.WithContext(ctx).Raw(raw, fromUTC, toUTC).Scan(&meters).Error; err != nil {
		return nil, err
	}
	out.DistMeters = meters

	return &out, nil
}

func metric(v, p float64) dto.Metric {
	return dto.Metric{Value: v, Previous: p, Delta: v - p}
}

func countMetric(v, p int64) dto.CountMetric {
	return dto.CountMetric{Value: v, Previous: p, Delta: v - p}
}

func defaultTZ(tz string) string {
	if tz == "" {
		return "Asia/Kolkata"
	}
	return tz
}

func buildRanges(period, dateYYYYMMDD string, loc *time.Location) (start, end, prevStart, prevEnd time.Time, err error) {
	var anchor time.Time
	if dateYYYYMMDD == "" {
		now := time.Now().In(loc)
		anchor = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	} else {
		// Parse as local date.
		t, e := time.ParseInLocation("2006-01-02", dateYYYYMMDD, loc)
		if e != nil {
			return time.Time{}, time.Time{}, time.Time{}, time.Time{}, fmt.Errorf("invalid date (expected YYYY-MM-DD): %w", e)
		}
		anchor = t
	}

	switch period {
	case "daily":
		start = anchor
		end = start.AddDate(0, 0, 1)
		prevStart = start.AddDate(0, 0, -1)
		prevEnd = start
		return
	case "monthly":
		start = time.Date(anchor.Year(), anchor.Month(), 1, 0, 0, 0, 0, loc)
		end = start.AddDate(0, 1, 0)
		prevStart = start.AddDate(0, -1, 0)
		prevEnd = start
		return
	default:
		return time.Time{}, time.Time{}, time.Time{}, time.Time{}, fmt.Errorf("invalid period: %q", period)
	}
}

