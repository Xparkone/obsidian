CREATE TABLE IF NOT EXISTS argocd_instance (
 id BIGINT AUTO_INCREMENT PRIMARY KEY,
 code VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL UNIQUE,
 config JSON NOT NULL,
 name VARCHAR(128) GENERATED ALWAYS AS (config->>'$.name') STORED,
 server_url VARCHAR(512) GENERATED ALWAYS AS (config->>'$.server_url') STORED,
 enabled BOOLEAN NOT NULL,
 config_version BIGINT NOT NULL DEFAULT 1,
 health_status VARCHAR(16) NOT NULL DEFAULT 'unknown',
 last_check_at DATETIME(6),
 last_error VARCHAR(160) NOT NULL DEFAULT '',
 created_at DATETIME(6) DEFAULT CURRENT_TIMESTAMP(6),
 updated_at DATETIME(6) DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
 deleted_at DATETIME(6),
 INDEX active_instances(deleted_at, enabled, health_status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
