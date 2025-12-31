-- Drop indexes
DROP INDEX IF EXISTS idx_irrigation_data_start_time;
DROP INDEX IF EXISTS idx_irrigation_data_irrigation_sector_id;
DROP INDEX IF EXISTS idx_irrigation_data_farm_id;
DROP INDEX IF EXISTS idx_irrigation_sectors_farm_id;

-- Drop tables
DROP TABLE IF EXISTS irrigation_data;
DROP TABLE IF EXISTS irrigation_sectors;
DROP TABLE IF EXISTS farms;