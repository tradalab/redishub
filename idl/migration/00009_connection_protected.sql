-- +goose Up
-- protected keeps the step-up and connection.admin on scripts. Connections made before the
-- column keep those rules, so every existing row starts protected; new ones default to off.
ALTER TABLE connection ADD COLUMN protected INTEGER NOT NULL DEFAULT 0;
UPDATE connection SET protected = 1;

-- +goose Down
ALTER TABLE connection DROP COLUMN protected;
