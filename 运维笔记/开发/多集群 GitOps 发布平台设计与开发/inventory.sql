CREATE TABLE IF NOT EXISTS argocd_inventory (
 argocd_id BIGINT PRIMARY KEY,
 last_attempt DATETIME(6) NOT NULL,
 last_success DATETIME(6),
 error_message VARCHAR(180) NOT NULL,
 cluster_count INT NOT NULL DEFAULT 0,
 application_count INT NOT NULL DEFAULT 0,
 FOREIGN KEY(argocd_id) REFERENCES argocd_instance(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
