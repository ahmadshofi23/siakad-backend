-- Seed default admin user (password: admin123)
-- Password hash for 'admin123': $2a$10$4uOzCz4q7tgd/jr7GGKXY.lsnG8ipV00heB8VPNNfgCW/yzGsgDMO
INSERT IGNORE INTO users (username, email, password, full_name, role, is_active) 
VALUES ('admin', 'admin@siakad.com', '$2a$10$4uOzCz4q7tgd/jr7GGKXY.lsnG8ipV00heB8VPNNfgCW/yzGsgDMO', 'Administrator', 'admin', TRUE);
