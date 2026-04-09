package billing

import (
	"fmt"
	"math"
	"sort"

	"prepaid-billing/internal/model"
)

// ProgressiveCost calculates total bill amount for total units using progressive slabs.
func ProgressiveCost(units float64, slabs []model.TariffSlab) (float64, error) {
	if units <= 0 {
		return 0, nil
	}
	if len(slabs) == 0 {
		return 0, fmt.Errorf("no tariff slabs configured")
	}

	// Ensure ordered by slab_order.
	sort.Slice(slabs, func(i, j int) bool { return slabs[i].SlabOrder < slabs[j].SlabOrder })

	var total float64
	u := units
	for _, s := range slabs {
		lower := s.MinUnits
		if u <= lower {
			continue
		}

		upper := math.Inf(1)
		if s.MaxUnits != nil {
			upper = *s.MaxUnits
		}

		end := u
		if end > upper {
			end = upper
		}

		billed := end - lower
		if billed > 0 {
			total += billed * s.Rate
		}
	}

	if total < 0 {
		total = 0
	}
	return total, nil
}

// IncrementalCost returns the additional cost between prevUnits and nextUnits.
// This is what we use per 15-minute interval.
func IncrementalCost(prevUnits, nextUnits float64, slabs []model.TariffSlab) (float64, error) {
	if nextUnits <= prevUnits {
		return 0, nil
	}
	c1, err := ProgressiveCost(prevUnits, slabs)
	if err != nil {
		return 0, err
	}
	c2, err := ProgressiveCost(nextUnits, slabs)
	if err != nil {
		return 0, err
	}
	d := c2 - c1
	if d < 0 {
		d = 0
	}
	return d, nil
}

