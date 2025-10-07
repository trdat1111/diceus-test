CREATE DATABASE IF NOT EXISTS diceus_test;

USE diceus_test;

CREATE TABLE IF NOT EXISTS messages (
    id INT AUTO_INCREMENT PRIMARY KEY,
    `to` VARCHAR(20) NOT NULL,
    content VARCHAR(160) NOT NULL,
    is_sent BOOLEAN DEFAULT FALSE,
    message_id VARCHAR(255) NULL,
    sent_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_is_sent (is_sent),
    INDEX idx_created_at (created_at)
);

-- Insert sample messages for testing
INSERT INTO messages (`to`, content, is_sent) VALUES 
('+905551111111', 'Test message 1', FALSE),
('+905551111112', 'Test message 2', FALSE),
('+905551111113', 'Test message 3', FALSE),
('+905551111114', 'Test message 4', FALSE),
('+905551111115', 'Test message 5', FALSE);