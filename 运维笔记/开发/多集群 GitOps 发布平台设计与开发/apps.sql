CREATE TABLE IF NOT EXISTS argocd_application (
 id BIGINT AUTO_INCREMENT PRIMARY KEY,
 argocd_id BIGINT NOT NULL,
 app_namespace VARCHAR(253) NOT NULL,
 app_name VARCHAR(253) NOT NULL,
 project VARCHAR(253) NOT NULL,
 destination_name VARCHAR(255) NOT NULL,
 destination_server VARCHAR(640) NOT NULL,
 namespace VARCHAR(253) NOT NULL,
 sync_status VARCHAR(64) NOT NULL,
 health_status VARCHAR(64) NOT NULL,
 current_revision TEXT NOT NULL,
 auto_sync BOOLEAN NOT NULL,
 collected_at DATETIME(6) NOT NULL,
 UNIQUE KEY instance_app(argocd_id,app_namespace,app_name),
 FOREIGN KEY(argocd_id) REFERENCES argocd_instance(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
