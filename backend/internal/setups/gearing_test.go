package setups

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"

	"github.com/BlinovDev/rc-setup-hub/backend/internal/chassis"
)

func TestVerifiedMSTGearing(t *testing.T) {
	// MST MRX GT V1.5 p.27 and FRX RS A p.12. The charts differ slightly from exact
	// tooth math; assert both the exact internal ratio and chart proximity.
	for _, tc := range []struct {
		name            string
		gears           chassis.MSTGearPairs
		internal, chart float64
	}{
		{"MRX GT V1.5", chassis.MSTGearPairs{GearA: 30, GearB: 28, TailGearA: 38, TailGearB: 19, BigBevelGear: 40, SmallBevelGear: 13}, 600.0 / 91, 14.38},
		{"FRX RS", chassis.MSTGearPairs{GearA: 30, GearB: 28, TailGearA: 38, TailGearB: 19, BigBevelGear: 42, SmallBevelGear: 11}, 90.0 / 11, 17.84},
		{"FRX RS low tail", chassis.MSTGearPairs{GearA: 30, GearB: 28, TailGearA: 36, TailGearB: 21, BigBevelGear: 42, SmallBevelGear: 11}, 540.0 / 77, 15.25},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := DataV1{Gearing: &Gearing{Mode: "advanced", TransmissionType: chassis.MSTThreeStage, InternalGears: &tc.gears}}
			if err := normalizeGearing(&g); err != nil {
				t.Fatal(err)
			}
			got, ok := g.Gearing.InternalGears.Ratio()
			if !ok {
				t.Fatal("verified gears rejected")
			}
			if math.Abs(got-tc.internal) > 1e-12 || math.Abs(got*(48.0/22)-tc.chart) > 0.06 {
				t.Fatal(got, tc.internal, tc.chart)
			}
		})
	}
}

func TestGearingValidation(t *testing.T) {
	for _, raw := range []string{
		`{"mode":"stock","pinion_teeth":1.5}`, `{"mode":"stock","pinion_teeth":0}`,
		`{"mode":"custom","spur_teeth":-4}`, `{"mode":"custom","internal_ratio":0}`,
		`{"mode":"custom","internal_ratio":1e999}`, `{"mode":"automatic"}`,
		`{"mode":"custom","internal_gears":{}}`, `{"mode":"stock","transmission_type":"mst_three_stage"}`,
		`{"mode":"advanced","transmission_type":"unverified"}`,
		`{"mode":"advanced","transmission_type":"mst_three_stage","internal_gears":{"gear_a":30}}`,
	} {
		t.Run(raw, func(t *testing.T) {
			var g Gearing
			if err := json.Unmarshal([]byte(raw), &g); err == nil {
				if err := normalizeGearing(&DataV1{Gearing: &g}); err == nil {
					t.Fatal("invalid configuration accepted")
				}
			}
		})
	}
}

func TestGearingSnapshotLifecycle(t *testing.T) {
	f := newSearchFixture(t)
	ctx := t.Context()
	ratio := 2.6
	gears := chassis.MSTGearPairs{GearA: 30, GearB: 28, TailGearA: 38, TailGearB: 19, BigBevelGear: 42, SmallBevelGear: 11}
	config := chassis.Transmission{InternalRatio: &ratio, TransmissionType: chassis.MSTThreeStage, FactoryGears: &gears}
	setCatalog := func(config chassis.Transmission) {
		t.Helper()
		if _, err := f.catalog.UpdateModel(ctx, f.rd.ID, f.rd.Name, nil, config); err != nil {
			t.Fatal(err)
		}
	}
	setCatalog(config)
	create := func(model *string, mode string) Setup {
		t.Helper()
		supplied := 99.0
		pinion, spur := int32(24), int32(84)
		g := &Gearing{Mode: mode, PinionTeeth: &pinion, SpurTeeth: &spur, InternalRatio: &supplied}
		if mode == "advanced" {
			g.TransmissionType = chassis.MSTThreeStage
			g.InternalGears = &gears
		}
		row, err := createReviewedFixture(t, f.service, ctx, f.owner.ID, CreateInput{
			Title: "Gearing", ChassisModelID: model, Visibility: Public,
			Data: &DataV1{Gearing: g, Electronics: &Electronics{Motor: "10.5T"}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return row
	}
	checkRatio := func(setup Setup, want float64) {
		t.Helper()
		if setup.Data.Gearing == nil || setup.Data.Gearing.InternalRatio == nil || math.Abs(*setup.Data.Gearing.InternalRatio-want) > 1e-12 {
			t.Fatalf("ratio: %+v want %v", setup.Data.Gearing, want)
		}
	}
	stock := create(&f.rd.ID, "stock")
	checkRatio(stock, 2.6)
	advanced := create(&f.rd.ID, "advanced")
	checkRatio(advanced, 90.0/11)
	custom := create(nil, "custom")
	checkRatio(custom, 99)
	partial := create(nil, "stock")
	if partial.Data.Gearing.InternalRatio != nil || partial.Data.Gearing.PinionTeeth == nil {
		t.Fatal("unknown ratio was invented")
	}
	newRatio := 2.85
	setCatalog(chassis.Transmission{InternalRatio: &newRatio})
	fresh := create(&f.rd.ID, "stock")
	checkRatio(fresh, 2.85)
	patch := func(record Setup, input PatchInput) Setup {
		t.Helper()
		got, err := f.service.Patch(ctx, f.owner.ID, record.ID, input)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	title := "Same snapshot"
	stock = patch(stock, PatchInput{Title: NullableString{Present: true, Value: &title}})
	checkRatio(stock, 2.6)
	data := stock.Data
	untrusted := 123.0
	data.Gearing.InternalRatio = &untrusted
	stock = patch(stock, PatchInput{Data: OptionalData{Present: true, Value: &data}})
	checkRatio(stock, 2.6)
	advanced = patch(advanced, PatchInput{Title: NullableString{Present: true, Value: &title}})
	checkRatio(advanced, 90.0/11)
	if advanced.ModerationStatus != Approved {
		t.Fatal("gearing edit changed moderation")
	}
	for _, record := range []Setup{stock, advanced} {
		clone, err := f.service.Clone(ctx, f.friend.ID, record.ID, CloneInput{RequestID: record.ID})
		if err != nil || !reflect.DeepEqual(clone.Data.Gearing, record.Data.Gearing) {
			t.Fatal(clone, err)
		}
	}
	compared, err := f.service.Compare(ctx, "", stock.ID, advanced.ID)
	if err != nil || !reflect.DeepEqual(compared.Right.Data.Gearing, advanced.Data.Gearing) {
		t.Fatal(compared, err)
	}
	stock = patch(stock, PatchInput{RefreshStockGearing: true})
	checkRatio(stock, 2.85)
	if stock.ModerationStatus != Approved {
		t.Fatal("stock refresh changed moderation")
	}
	stock = patch(stock, PatchInput{ChassisModelID: NullableString{Present: true, Value: &f.sd.ID}})
	if stock.Data.Gearing.InternalRatio != nil {
		t.Fatal("carried ratio to another chassis")
	}
	data = stock.Data
	data.Gearing = nil
	stock = patch(stock, PatchInput{Data: OptionalData{Present: true, Value: &data}})
	if stock.Data.Gearing != nil || stock.Data.Electronics.Motor != "10.5T" {
		t.Fatal("removal changed unrelated fields")
	}
	if _, err := f.service.Create(ctx, f.owner.ID, CreateInput{Title: "Unsupported", Visibility: Private, ChassisModelID: &f.rd.ID, Data: &DataV1{Gearing: advanced.Data.Gearing}}); err == nil {
		t.Fatal("enabled Advanced on unsupported model")
	}
}
