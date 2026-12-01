-- +goose Up
ALTER TABLE chassis_models ADD COLUMN motor_position TEXT
    CHECK (motor_position IN ('front', 'rear'));

-- +goose Down
ALTER TABLE chassis_models DROP COLUMN motor_position;
