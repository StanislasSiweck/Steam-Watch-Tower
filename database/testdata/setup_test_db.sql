CREATE DATABASE IF NOT EXISTS watch_tower_test CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS 'watch_tower_test'@'localhost' IDENTIFIED BY 'watch_tower_test';
CREATE USER IF NOT EXISTS 'watch_tower_test'@'127.0.0.1' IDENTIFIED BY 'watch_tower_test';
GRANT ALL PRIVILEGES ON watch_tower_test.* TO 'watch_tower_test'@'localhost';
GRANT ALL PRIVILEGES ON watch_tower_test.* TO 'watch_tower_test'@'127.0.0.1';
FLUSH PRIVILEGES;
