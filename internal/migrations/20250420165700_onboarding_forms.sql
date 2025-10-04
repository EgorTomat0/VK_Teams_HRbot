-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS onboarding_form (
    id SERIAL PRIMARY KEY,
    survey JSONB
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS onboarding_form;
-- +goose StatementEnd