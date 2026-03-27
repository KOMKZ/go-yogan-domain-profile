CREATE TABLE IF NOT EXISTS `sys_api_resources` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `method` VARCHAR(10) NOT NULL,
    `path` VARCHAR(200) NOT NULL,
    `handler_name` VARCHAR(300) NOT NULL DEFAULT '',
    `module` VARCHAR(50) NOT NULL DEFAULT '',
    `has_policy` TINYINT NOT NULL DEFAULT 0,
    `discovered_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_method_path` (`method`, `path`),
    KEY `idx_module` (`module`),
    KEY `idx_has_policy` (`has_policy`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `sys_api_policies` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `method` VARCHAR(10) NOT NULL,
    `path_pattern` VARCHAR(200) NOT NULL,
    `permission_code` VARCHAR(100) NOT NULL,
    `module` VARCHAR(50) NOT NULL DEFAULT '',
    `description` VARCHAR(200) NOT NULL DEFAULT '',
    `is_active` TINYINT NOT NULL DEFAULT 1,
    `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_method_path_pattern` (`method`, `path_pattern`),
    KEY `idx_permission_code` (`permission_code`),
    KEY `idx_module` (`module`),
    KEY `idx_is_active` (`is_active`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `sys_ui_policies` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `route_path` VARCHAR(200) NOT NULL,
    `action_id` VARCHAR(50) NOT NULL,
    `permission_code` VARCHAR(100) NOT NULL,
    `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (`id`),
    KEY `idx_route_path` (`route_path`),
    KEY `idx_permission_code` (`permission_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
