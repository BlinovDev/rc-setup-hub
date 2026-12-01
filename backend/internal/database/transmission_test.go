package database_test

import (
	"context"
	"testing"

	"github.com/BlinovDev/rc-setup-hub/backend/internal/database"
	"github.com/BlinovDev/rc-setup-hub/backend/internal/database/dbtest"
)

func TestTransmissionMigrationPreservesCatalogAndSetups(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	provider, err := database.MigrationProvider(pool)
	if err != nil {
		t.Fatal(err)
	}
	defer provider.Close()
	if _, err := provider.DownTo(ctx, 13); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `WITH u AS (INSERT INTO users(google_subject,email,nickname) VALUES('transmission','transmission@test','Transmission') RETURNING id),
 b AS (INSERT INTO chassis_brands(name) VALUES('Brand') RETURNING id),
 m AS (INSERT INTO chassis_models(brand_id,name,is_active) SELECT id,'Legacy',false FROM b RETURNING id)
 INSERT INTO setups(owner_id,chassis_model_id,title,visibility,data) SELECT u.id,m.id,'Original','private','{"suspension":{"front":{"camber_deg":0}}}' FROM u,m`); err != nil {
		t.Fatal(err)
	}
	var beforeModel, beforeSetup, afterModel, afterSetup string
	snapshot := func(model, setup *string) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT (to_jsonb(m)-'internal_ratio'-'transmission_type'-'factory_gears')::text,to_jsonb(s)::text FROM chassis_models m JOIN setups s ON s.chassis_model_id=m.id`).Scan(model, setup); err != nil {
			t.Fatal(err)
		}
	}
	snapshot(&beforeModel, &beforeSetup)
	if _, err := provider.Up(ctx); err != nil {
		t.Fatal(err)
	}
	var unspecified bool
	if err := pool.QueryRow(ctx, `SELECT internal_ratio IS NULL AND factory_gears IS NULL AND transmission_type='standard' FROM chassis_models`).Scan(&unspecified); err != nil || !unspecified {
		t.Fatal(unspecified, err)
	}
	snapshot(&afterModel, &afterSetup)
	if beforeModel != afterModel || beforeSetup != afterSetup {
		t.Fatal("migration changed legacy data")
	}
	for _, sql := range []string{
		`UPDATE chassis_models SET internal_ratio='NaN'`,
		`UPDATE chassis_models SET internal_ratio='Infinity'`,
		`UPDATE chassis_models SET internal_ratio=-1`,
		`UPDATE chassis_models SET transmission_type='unknown'`,
		`UPDATE chassis_models SET factory_gears='{}'`,
	} {
		if _, err := pool.Exec(ctx, sql); err == nil {
			t.Fatal("database accepted", sql)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE chassis_models SET internal_ratio=2.600000001,transmission_type='mst_three_stage'`); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 13); err != nil {
		t.Fatal(err)
	}
	snapshot(&afterModel, &afterSetup)
	if beforeModel != afterModel || beforeSetup != afterSetup {
		t.Fatal("rollback changed legacy data")
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatal(err)
	}
}
