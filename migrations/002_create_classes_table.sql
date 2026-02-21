-- Create classes table
CREATE TABLE IF NOT EXISTS classes (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    level INT NOT NULL CHECK(level BETWEEN 1 AND 6),
    academic_year VARCHAR(9) NOT NULL,
    semester ENUM('1', '2') NOT NULL,
    homeroom_teacher_id INT,
    capacity INT DEFAULT 30,
    room VARCHAR(50),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_level (level),
    INDEX idx_academic_year (academic_year),
    INDEX idx_is_active (is_active),
    UNIQUE KEY unique_class (name, academic_year, semester)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
