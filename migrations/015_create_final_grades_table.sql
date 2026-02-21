-- Migration: Create final_grades table
-- Description: Table untuk menyimpan nilai akhir hasil kalkulasi

CREATE TABLE IF NOT EXISTS final_grades (
    id INT AUTO_INCREMENT PRIMARY KEY,
    student_id INT NOT NULL,
    class_id INT NOT NULL,
    subject_id INT NOT NULL,
    final_score DECIMAL(5,2) NOT NULL DEFAULT 0.00,
    letter_grade ENUM('A', 'B', 'C', 'D', 'E') NOT NULL,
    predicate ENUM('sangat_baik', 'baik', 'cukup', 'kurang') NOT NULL,
    description TEXT,
    kkm DECIMAL(5,2) NOT NULL DEFAULT 70.00,
    is_passed BOOLEAN NOT NULL DEFAULT TRUE,
    academic_year VARCHAR(9) NOT NULL DEFAULT '2024/2025',
    semester ENUM('ganjil', 'genap') NOT NULL DEFAULT 'ganjil',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    -- Foreign keys
    CONSTRAINT fk_final_grade_student FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE,
    CONSTRAINT fk_final_grade_class FOREIGN KEY (class_id) REFERENCES classes(id) ON DELETE CASCADE,
    CONSTRAINT fk_final_grade_subject FOREIGN KEY (subject_id) REFERENCES subjects(id) ON DELETE CASCADE,
    
    -- Indexes
    INDEX idx_student_year (student_id, academic_year, semester),
    INDEX idx_class_subject (class_id, subject_id),
    INDEX idx_passed (is_passed),
    
    -- Unique constraint: satu siswa hanya bisa punya satu nilai akhir per mapel per semester
    UNIQUE KEY unique_student_subject (student_id, subject_id, academic_year, semester),
    
    -- Constraint: score harus 0-100
    CONSTRAINT check_final_score_range CHECK (final_score >= 0 AND final_score <= 100)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Rollback
-- DROP TABLE IF EXISTS final_grades;
