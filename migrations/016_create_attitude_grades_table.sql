-- Migration: Create attitude_grades table
-- Description: Table untuk menyimpan nilai sikap (spiritual dan sosial)

CREATE TABLE IF NOT EXISTS attitude_grades (
    id INT AUTO_INCREMENT PRIMARY KEY,
    student_id INT NOT NULL,
    class_id INT NOT NULL,
    aspect_type ENUM('spiritual', 'social') NOT NULL,
    aspect_name VARCHAR(100) NOT NULL,
    grade ENUM('A', 'B', 'C', 'D') NOT NULL,
    description TEXT,
    academic_year VARCHAR(9) NOT NULL DEFAULT '2024/2025',
    semester ENUM('ganjil', 'genap') NOT NULL DEFAULT 'ganjil',
    created_by INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    -- Foreign keys
    CONSTRAINT fk_attitude_grade_student FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE,
    CONSTRAINT fk_attitude_grade_class FOREIGN KEY (class_id) REFERENCES classes(id) ON DELETE CASCADE,
    CONSTRAINT fk_attitude_grade_creator FOREIGN KEY (created_by) REFERENCES users(id),
    
    -- Indexes
    INDEX idx_student_year (student_id, academic_year, semester),
    INDEX idx_aspect_type (aspect_type),
    INDEX idx_class (class_id),
    
    -- Unique constraint: satu siswa hanya bisa punya satu nilai per aspek sikap
    UNIQUE KEY unique_student_aspect (student_id, aspect_type, aspect_name, academic_year, semester)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Rollback
-- DROP TABLE IF EXISTS attitude_grades;
