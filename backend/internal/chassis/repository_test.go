package chassis

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/BlinovDev/rc-setup-hub/backend/internal/database/dbtest"
)

func TestNameValidation(t *testing.T) {
	for _, tc := range []struct {
		input, want string
		err         error
	}{
		{" Yokomo ", "Yokomo", nil}, {"", "", ErrInvalidName}, {"  ", "", ErrInvalidName},
		{strings.Repeat("a", 101), "", ErrInvalidName}, {"bad\x00name", "", ErrInvalidName}, {" Custom ", "", ErrCustomName},
	} {
		got, err := validateName(tc.input)
		if got != tc.want || !errors.Is(err, tc.err) {
			t.Fatalf("%q: %q %v", tc.input, got, err)
		}
	}
}
func TestCatalogPersistence(t *testing.T) {
	pool := dbtest.New(t)
	repo := NewRepository(pool)
	service := NewService(repo)
	ctx := context.Background()
	brand, err := service.CreateBrand(ctx, " Yokomo ")
	if err != nil || brand.Name != "Yokomo" || !brand.IsActive {
		t.Fatal(brand, err)
	}
	if _, err := repo.CreateBrand(ctx, "YOKOMO"); !errors.Is(err, ErrDuplicate) {
		t.Fatal("duplicate brand", err)
	}
	second, err := service.CreateBrand(ctx, "Other")
	if err != nil {
		t.Fatal(err)
	}
	model, err := service.CreateModel(ctx, brand.ID, " RD2.0 ", nil, Transmission{})
	if err != nil || model.Name != "RD2.0" || !model.IsActive {
		t.Fatal(model, err)
	}
	if _, err := repo.CreateModel(ctx, brand.ID, "rd2.0", nil, Transmission{}); !errors.Is(err, ErrDuplicate) {
		t.Fatal("same-brand duplicate", err)
	}
	if _, err := repo.CreateModel(ctx, second.ID, "rd2.0", nil, Transmission{}); err != nil {
		t.Fatal("different-brand name", err)
	}
	brand, err = service.RenameBrand(ctx, brand.ID, " Yokomo Racing ")
	if err != nil || brand.Name != "Yokomo Racing" {
		t.Fatal(brand, err)
	}
	if _, err := service.RenameBrand(ctx, second.ID, "YOKOMO RACING"); !errors.Is(err, ErrDuplicate) {
		t.Fatal("rename duplicate brand", err)
	}
	model, err = service.UpdateModel(ctx, model.ID, " RD2.0 Limited ", nil, Transmission{})
	if err != nil || model.BrandID != brand.ID || model.Name != "RD2.0 Limited" {
		t.Fatal(model, err)
	}
	duplicate, err := service.CreateModel(ctx, brand.ID, "Other model", nil, Transmission{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateModel(ctx, duplicate.ID, "rd2.0 limited", nil, Transmission{}); !errors.Is(err, ErrDuplicate) {
		t.Fatal("rename duplicate model", err)
	}
	if _, err := service.SetModelActive(ctx, model.ID, false); err != nil {
		t.Fatal(err)
	}
	active, err := service.ActiveModels(ctx, brand.ID)
	if err != nil || len(active) != 1 || active[0].ID != duplicate.ID {
		t.Fatal("inactive model leaked", active, err)
	}
	state, err := service.GetModel(ctx, model.ID)
	if err != nil || state.IsActive || !state.BrandActive || state.BrandName != "Yokomo Racing" {
		t.Fatal("inactive record lost", state, err)
	}
	if _, err := service.SetModelActive(ctx, model.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SetBrandActive(ctx, brand.ID, false); err != nil {
		t.Fatal(err)
	}
	brands, err := service.ActiveBrands(ctx)
	if err != nil || len(brands) != 1 || brands[0].ID != second.ID {
		t.Fatal("inactive brand leaked", brands, err)
	}
	if _, err := service.ActiveModels(ctx, brand.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("inactive brand client result", err)
	}
	direct, err := repo.ActiveModels(ctx, brand.ID)
	if err != nil || len(direct) != 0 {
		t.Fatal("SQL parent filter missing", direct, err)
	}
	state, err = service.GetModel(ctx, model.ID)
	if err != nil || !state.IsActive || state.BrandActive {
		t.Fatal("cascade-disable or record lost", state, err)
	}
	if _, err := service.CreateModel(ctx, brand.ID, "Not allowed", nil, Transmission{}); !errors.Is(err, ErrInactiveBrand) {
		t.Fatal("inactive parent accepted", err)
	}
	if _, err := repo.CreateModel(ctx, brand.ID, "Not allowed", nil, Transmission{}); !errors.Is(err, ErrInactiveBrand) {
		t.Fatal("repository active guard missing", err)
	}
	all, err := service.ListModels(ctx)
	if err != nil || len(all) != 3 {
		t.Fatal("historical models lost", all, err)
	}
	if _, err := service.SetBrandActive(ctx, brand.ID, true); err != nil {
		t.Fatal(err)
	}
	active, err = service.ActiveModels(ctx, brand.ID)
	if err != nil || len(active) != 2 {
		t.Fatal("enable did not restore selection", active, err)
	}
	unknown := "00000000-0000-0000-0000-000000000000"
	for _, err := range []error{func() error { _, e := service.GetModel(ctx, unknown); return e }(), func() error { _, e := service.CreateModel(ctx, unknown, "Model", nil, Transmission{}); return e }(), func() error { _, e := service.RenameBrand(ctx, unknown, "Brand"); return e }(), func() error { _, e := service.SetModelActive(ctx, unknown, false); return e }()} {
		if !errors.Is(err, ErrNotFound) {
			t.Fatal("unknown catalog result", err)
		}
	}
	if _, err := service.GetModel(ctx, "invalid"); !errors.Is(err, ErrInvalidID) {
		t.Fatal(err)
	}
	if _, err := service.CreateBrand(ctx, "Custom"); !errors.Is(err, ErrCustomName) {
		t.Fatal(err)
	}
	var custom int
	if err := pool.QueryRow(ctx, "SELECT (SELECT count(*) FROM chassis_brands WHERE lower(name)='custom')+(SELECT count(*) FROM chassis_models WHERE lower(name)='custom')").Scan(&custom); err != nil || custom != 0 {
		t.Fatal("custom record present", custom, err)
	}
}

func TestMotorPositionCatalog(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	s := NewService(NewRepository(pool))
	b, err := s.CreateBrand(ctx, "Motor test")
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []MotorPosition{"", MotorFront, MotorRear} {
		var position *MotorPosition
		if value != "" {
			v := value
			position = &v
		}
		m, err := s.CreateModel(ctx, b.ID, "Model "+string(value), position, Transmission{})
		if err != nil {
			t.Fatal(err)
		}
		if m.MotorPositionValue() != value {
			t.Fatal(m)
		}
		for _, next := range []MotorPosition{MotorFront, MotorRear, ""} {
			var p *MotorPosition
			if next != "" {
				v := next
				p = &v
			}
			updated, err := s.UpdateModel(ctx, m.ID, m.Name, p, Transmission{})
			if err != nil || updated.MotorPositionValue() != next {
				t.Fatal(updated, err)
			}
			loaded, err := s.GetModel(ctx, m.ID)
			if err != nil || loaded.MotorPositionValue() != next {
				t.Fatal(loaded, err)
			}
		}
	}
	var modelID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM chassis_models LIMIT 1`).Scan(&modelID); err != nil {
		t.Fatal(err)
	}
	for _, value := range []MotorPosition{"mid", "FRONT", " front", ""} {
		if _, err := s.CreateModel(ctx, b.ID, "Invalid", &value, Transmission{}); !errors.Is(err, ErrInvalidMotorPosition) {
			t.Fatal(value, err)
		}
		if _, err := s.UpdateModel(ctx, modelID, "Invalid update", &value, Transmission{}); !errors.Is(err, ErrInvalidMotorPosition) {
			t.Fatal("update accepted", value, err)
		}
		if _, err := pool.Exec(ctx, `UPDATE chassis_models SET motor_position=$1`, value); err == nil {
			t.Fatal("database accepted", value)
		}
	}
}
