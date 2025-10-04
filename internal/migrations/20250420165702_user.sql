-- +goose Up
-- +goose StatementBegin
CREATE TYPE role as ENUM('owner', 'hr', 'employee');
CREATE TABLE IF NOT EXISTS "user" (
    id SERIAL PRIMARY KEY,
    user_id VARCHAR,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    department_id INT,
    role role,
    FOREIGN KEY (department_id) REFERENCES departments(id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "user";
DROP TYPE role;
-- +goose StatementEnd
