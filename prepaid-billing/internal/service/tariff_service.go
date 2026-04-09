package service

import (
	"context"
	"sort"

	"prepaid-billing/internal/dto"
	"prepaid-billing/internal/model"
	"prepaid-billing/internal/repository"
)

type TariffService struct {
	repo repository.TariffRepository
}

func NewTariffService(repo repository.TariffRepository) *TariffService {
	return &TariffService{repo: repo}
}

func (s *TariffService) GetSlabs(ctx context.Context, location string) (*dto.TariffResponse, error) {
	if location == "" {
		return nil, repository.ErrInvalidInput
	}
	slabs, err := s.repo.ListSlabsByLocation(ctx, location)
	if err != nil {
		return nil, err
	}
	out := &dto.TariffResponse{Location: location, Slabs: make([]dto.TariffSlabDTO, 0, len(slabs))}
	for _, slab := range slabs {
		out.Slabs = append(out.Slabs, dto.TariffSlabDTO{
			MinUnits: slab.MinUnits,
			MaxUnits: slab.MaxUnits,
			Rate:     slab.Rate,
		})
	}
	return out, nil
}

func (s *TariffService) ReplaceSlabs(ctx context.Context, location string, slabs []dto.TariffSlabDTO) error {
	if location == "" {
		return repository.ErrInvalidInput
	}
	if len(slabs) == 0 {
		return repository.ErrInvalidInput
	}

	// Sort by min_units then max_units to produce stable slab_order.
	sort.Slice(slabs, func(i, j int) bool {
		if slabs[i].MinUnits == slabs[j].MinUnits {
			mi := slabs[i].MaxUnits
			mj := slabs[j].MaxUnits
			if mi == nil && mj != nil {
				return false
			}
			if mi != nil && mj == nil {
				return true
			}
			if mi == nil && mj == nil {
				return false
			}
			return *mi < *mj
		}
		return slabs[i].MinUnits < slabs[j].MinUnits
	})

	modelSlabs := make([]model.TariffSlab, 0, len(slabs))
	for i, slab := range slabs {
		if slab.Rate < 0 {
			return repository.ErrInvalidInput
		}
		modelSlabs = append(modelSlabs, model.TariffSlab{
			Location:  location,
			SlabOrder: i + 1,
			MinUnits:  slab.MinUnits,
			MaxUnits:  slab.MaxUnits,
			Rate:      slab.Rate,
		})
	}

	return s.repo.ReplaceSlabsForLocation(ctx, location, modelSlabs)
}

