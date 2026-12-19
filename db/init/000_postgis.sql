-- Enable PostGIS for spatial columns (boundaries from TNGIS WFS).
-- Runs only on a fresh volume; existing databases enable it via the Go
-- spatial EnsureSchema (CREATE EXTENSION IF NOT EXISTS postgis).
CREATE EXTENSION IF NOT EXISTS postgis;
