package chassis

import (
	"errors"
	"math"
)

type TransmissionType string

const (
	Standard      TransmissionType = "standard"
	MSTThreeStage TransmissionType = "mst_three_stage"
)

var ErrInvalidTransmission = errors.New("invalid transmission: use a finite positive ratio and complete positive gear pairs for a supported layout")

// MSTGearPairs records the three reductions shown in MST's FRX RS and MRX GT V1.5 manuals.
type MSTGearPairs struct {
	GearA          int32 `json:"gear_a"`
	GearB          int32 `json:"gear_b"`
	TailGearA      int32 `json:"tail_gear_a"`
	TailGearB      int32 `json:"tail_gear_b"`
	BigBevelGear   int32 `json:"big_bevel_gear"`
	SmallBevelGear int32 `json:"small_bevel_gear"`
}

func (g MSTGearPairs) Ratio() (float64, bool) {
	if g.GearA <= 0 || g.GearB <= 0 || g.TailGearA <= 0 || g.TailGearB <= 0 ||
		g.BigBevelGear <= 0 || g.SmallBevelGear <= 0 {
		return 0, false
	}
	return (float64(g.GearA) / float64(g.GearB)) *
		(float64(g.TailGearA) / float64(g.TailGearB)) *
		(float64(g.BigBevelGear) / float64(g.SmallBevelGear)), true
}

type Transmission struct {
	InternalRatio    *float64         `json:"internal_ratio,omitempty"`
	TransmissionType TransmissionType `json:"transmission_type"`
	FactoryGears     *MSTGearPairs    `json:"factory_gears,omitempty"`
}

func (t *Transmission) normalize() error {
	if t.TransmissionType == "" {
		t.TransmissionType = Standard
	}
	if t.TransmissionType != Standard && t.TransmissionType != MSTThreeStage {
		return ErrInvalidTransmission
	}
	if t.InternalRatio != nil && !(*t.InternalRatio > 0 && *t.InternalRatio < math.Inf(1)) {
		return ErrInvalidTransmission
	}
	if t.FactoryGears != nil {
		if _, ok := t.FactoryGears.Ratio(); !ok || t.TransmissionType != MSTThreeStage {
			return ErrInvalidTransmission
		}
	}
	return nil
}
