-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS leave_request (
    id SERIAL PRIMARY KEY,
    user_id INT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    accepted_at DATE NULL,
    rejected_at DATE NULL,
    file_id INT UNIQUE,
    FOREIGN KEY (user_id) REFERENCES "user"(id),
    FOREIGN KEY (file_id) REFERENCES file(id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS leave_request;
-- +goose StatementEnd
