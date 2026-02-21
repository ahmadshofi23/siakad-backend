-- Migration: Create report_cards table
-- Description: Table untuk menyimpan raport siswa

CREATE TABLE IF NOT EXISTS report_cards (
    id INT AUTO_INCREMENT PRIMARY KEY,
    student_id INT NOT NULL,
    class_id INT NOT NULL,
    academic_year VARCHAR(9) NOT NULL DEFAULT '2024/2025',
    semester ENUM('ganjil', 'genap') NOT NULL DEFAULT 'ganjil',
    average_score DECIMAL(5,2),
    class_rank INT,
    parallel_rank INT,
    total_absences JSON,
    homeroom_notes TEXT,
    principal_notes TEXT,
    status ENUM('draft', 'published', 'printed') NOT NULL DEFAULT 'draft',
    published_at DATETIME,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    -- Foreign keys
    CONSTRAINT fk_report_card_student FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE,
    CONSTRAINT fk_report_card_class FOREIGN KEY (class_id) REFERENCES classes(id) ON DELETE CASCADE,
    
    -- Indexes
    INDEX idx_student_year (student_id, academic_year, semester),
    INDEX idx_class_year (class_id, academic_year, semester),
    INDEX idx_status (status),
    
    -- Unique constraint: satu siswa hanya bisa punya satu raport per semester
    UNIQUE KEY unique_student_year (student_id, academic_year, semester)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Rollback
-- DROP TABLE IF EXISTS report_cards;
