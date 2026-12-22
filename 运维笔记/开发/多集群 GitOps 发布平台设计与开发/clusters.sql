CREATE TABLE IF NOT EXISTS argocd_cluster (
 id BIGINT AUTO_INCREMENT PRIMARY KEY,
 argocd_id BIGINT NOT NULL,
 server VARCHAR(640) NOT NULL,
 cluster_name VARCHAR(255) NOT NULL,
 connection_status VARCHAR(64) NOT NULL,
 kubernetes_version VARCHAR(128) NOT NULL,
 collected_at DATETIME(6) NOT NULL,
 UNIQUE KEY instance_server(argocd_id,server),
 FOREIGN KEY(argocd_id) REFERENCES argocd_instance(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
