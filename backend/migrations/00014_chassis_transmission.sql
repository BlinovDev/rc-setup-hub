-- +goose Up
ALTER TABLE chassis_models
    ADD COLUMN internal_ratio DOUBLE PRECISION
        CHECK (internal_ratio > 0 AND internal_ratio < 'Infinity'::double precision),
    ADD COLUMN transmission_type TEXT NOT NULL DEFAULT 'standard'
        CHECK (transmission_type IN ('standard', 'mst_three_stage')),
    ADD COLUMN factory_gears JSONB
        CHECK (factory_gears IS NULL OR
            (transmission_type = 'mst_three_stage' AND jsonb_typeof(factory_gears) = 'object'));

-- +goose Down
ALTER TABLE chassis_models DROP COLUMN factory_gears,
    DROP COLUMN transmission_type, DROP COLUMN internal_ratio;
