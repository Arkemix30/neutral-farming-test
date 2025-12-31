-- Create farms table
CREATE TABLE IF NOT EXISTS farms (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create irrigation_sectors table
CREATE TABLE IF NOT EXISTS irrigation_sectors (
    id SERIAL PRIMARY KEY,
    farm_id INTEGER NOT NULL,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (farm_id) REFERENCES farms(id) ON DELETE CASCADE
);

-- Create irrigation_data table
CREATE TABLE IF NOT EXISTS irrigation_data (
    id SERIAL PRIMARY KEY,
    farm_id INTEGER NOT NULL,
    irrigation_sector_id INTEGER NOT NULL,
    start_time TIMESTAMP WITHOUT TIME ZONE NOT NULL,
    end_time TIMESTAMP WITHOUT TIME ZONE NOT NULL,
    nominal_amount NUMERIC(10,2) NOT NULL,
    real_amount NUMERIC(10,2) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (farm_id) REFERENCES farms(id) ON DELETE CASCADE,
    FOREIGN KEY (irrigation_sector_id) REFERENCES irrigation_sectors(id) ON DELETE CASCADE
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_irrigation_sectors_farm_id ON irrigation_sectors(farm_id);
CREATE INDEX IF NOT EXISTS idx_irrigation_data_farm_id ON irrigation_data(farm_id);
CREATE INDEX IF NOT EXISTS idx_irrigation_data_irrigation_sector_id ON irrigation_data(irrigation_sector_id);
CREATE INDEX IF NOT EXISTS idx_irrigation_data_start_time ON irrigation_data(start_time);