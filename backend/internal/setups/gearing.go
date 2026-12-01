package setups

import (
	"context"
	"errors"

	"github.com/BlinovDev/rc-setup-hub/backend/internal/chassis"
)

type Gearing struct {
	PinionTeeth      *int32                   `json:"pinion_teeth,omitempty"`
	SpurTeeth        *int32                   `json:"spur_teeth,omitempty"`
	Mode             string                   `json:"mode"`
	InternalRatio    *float64                 `json:"internal_ratio,omitempty"`
	TransmissionType chassis.TransmissionType `json:"transmission_type,omitempty"`
	InternalGears    *chassis.MSTGearPairs    `json:"internal_gears,omitempty"`
}

func normalizeGearing(data *DataV1) error {
	g := data.Gearing
	if g == nil {
		return nil
	}
	if *g == (Gearing{}) {
		data.Gearing = nil
		return nil
	}
	for _, teeth := range []*int32{g.PinionTeeth, g.SpurTeeth} {
		if teeth != nil && *teeth <= 0 {
			return invalid("gear tooth counts must be positive integers")
		}
	}
	if g.InternalRatio != nil && (!finite(*g.InternalRatio) || *g.InternalRatio <= 0) {
		return invalid("internal ratio must be finite and greater than zero")
	}
	switch g.Mode {
	case "stock", "custom":
		if g.InternalGears != nil || g.TransmissionType != "" {
			return invalid("internal gear pairs are only supported in advanced mode")
		}
	case "advanced":
		if g.TransmissionType != chassis.MSTThreeStage || g.InternalGears == nil {
			return invalid("advanced gearing requires a supported layout and all internal gear pairs")
		}
		_, ok := g.InternalGears.Ratio()
		if !ok {
			return invalid("all advanced gear tooth counts must be positive integers")
		}
	default:
		return invalid("gearing mode must be stock, custom or advanced")
	}
	return nil
}

// resolveGearing trusts only the previous snapshot or catalog for stock ratios.
// Only an unchanged advanced configuration can outlive catalog support for its layout.
func (s *Service) resolveGearing(ctx context.Context, setup *Setup, previous *Gearing, model *chassis.ModelState, changed, refresh bool) error {
	g := setup.Data.Gearing
	if refresh && (g == nil || g.Mode != "stock") {
		return invalid("refresh_stock_gearing requires stock gearing")
	}
	if g == nil || g.Mode == "custom" {
		return nil
	}
	if !changed && !refresh && previous != nil && g.Mode == previous.Mode {
		if g.Mode == "stock" {
			g.InternalRatio = previous.InternalRatio
			return nil
		}
		if previous.InternalGears != nil && g.TransmissionType == previous.TransmissionType &&
			*g.InternalGears == *previous.InternalGears {
			g.InternalRatio = previous.InternalRatio
			return nil
		}
	}
	if model == nil && setup.ChassisModelID != nil {
		catalogModel, err := s.catalog.GetModel(ctx, *setup.ChassisModelID)
		if errors.Is(err, chassis.ErrNotFound) {
			return ErrInvalidChassis
		}
		if err != nil {
			return err
		}
		model = &catalogModel
	}
	if g.Mode == "stock" {
		g.InternalRatio = nil
		if model != nil {
			g.InternalRatio = model.InternalRatio
		}
		return nil
	}
	if model == nil || model.TransmissionType != g.TransmissionType {
		return invalid("selected chassis does not support this advanced gearing layout")
	}
	ratio, _ := g.InternalGears.Ratio() // Validated before catalog resolution.
	g.InternalRatio = &ratio
	return nil
}
