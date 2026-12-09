CREATE DATABASE IF NOT EXISTS watch_tower_test CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS 'watch_tower_test'@'%' IDENTIFIED BY 'watch_tower_test';
GRANT ALL PRIVILEGES ON watch_tower_test.* TO 'watch_tower_test'@'%';
FLUSH PRIVILEGES;
