-- Initialize the inventory management database
CREATE DATABASE IF NOT EXISTS inventory_management;
USE inventory_management;

-- Create initial user (if not exists)
CREATE USER IF NOT EXISTS 'inventory_user'@'%' IDENTIFIED BY 'inventory_password';
GRANT ALL PRIVILEGES ON inventory_management.* TO 'inventory_user'@'%';
FLUSH PRIVILEGES;

-- The application will handle table creation through GORM migrations
