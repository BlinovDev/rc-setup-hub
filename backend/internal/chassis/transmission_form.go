package chassis

import (
	"net/http"
	"strconv"
	"strings"
)

func formTransmission(r *http.Request) (Transmission, error) {
	t := Transmission{TransmissionType: TransmissionType(r.PostForm.Get("transmission_type"))}
	if raw := strings.TrimSpace(r.PostForm.Get("internal_ratio")); raw != "" {
		ratio, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return t, ErrInvalidTransmission
		}
		t.InternalRatio = &ratio
	}
	var gears MSTGearPairs
	provided := false
	for _, field := range []struct {
		name  string
		value *int32
	}{
		{"gear_a", &gears.GearA}, {"gear_b", &gears.GearB},
		{"tail_gear_a", &gears.TailGearA}, {"tail_gear_b", &gears.TailGearB},
		{"big_bevel_gear", &gears.BigBevelGear}, {"small_bevel_gear", &gears.SmallBevelGear},
	} {
		if raw := strings.TrimSpace(r.PostForm.Get(field.name)); raw != "" {
			n, err := strconv.ParseInt(raw, 10, 32)
			if err != nil {
				return t, ErrInvalidTransmission
			}
			provided = true
			*field.value = int32(n)
		}
	}
	if provided {
		t.FactoryGears = &gears
	}
	return t, nil
}
