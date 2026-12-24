-- +goose Up
-- Where the user placed a device on the map. Without a row, the app places it.
CREATE TABLE device_positions (
  device_id bigint PRIMARY KEY REFERENCES devices(id) ON DELETE CASCADE,
  x int NOT NULL CHECK (x BETWEEN -20000 AND 20000),
  y int NOT NULL CHECK (y BETWEEN -20000 AND 20000),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE device_positions;
