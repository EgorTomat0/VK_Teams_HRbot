-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS file (
    id SERIAL PRIMARY KEY,
    file_id VARCHAR
    );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS leave_request;
-- +goose StatementEnd