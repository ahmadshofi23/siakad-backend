-- Migration: Create student_grades table
-- Description: Table untuk menyimpan nilai siswa per komponen penilaian

CREATE TABLE IF NOT EXISTS student_grades (
    id INT AUTO_INCREMENT PRIMARY KEY,
    student_id INT NOT NULL,
    class_id INT NOT NULL,
    subject_id INT NOT NULL,
    component_id INT NOT NULL,
    score DECIMAL(5,2) NOT NULL DEFAULT 0.00,
    academic_year VARCHAR(9) NOT NULL DEFAULT '2024/2025',
    semester ENUM('ganjil', 'genap') NOT NULL DEFAULT 'ganjil',
    notes TEXT,
    created_by INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    -- Foreign keys
    CONSTRAINT fk_student_grade_student FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE,
    CONSTRAINT fk_student_grade_class FOREIGN KEY (class_id) REFERENCES classes(id) ON DELETE CASCADE,
    CONSTRAINT fk_student_grade_subject FOREIGN KEY (subject_id) REFERENCES subjects(id) ON DELETE CASCADE,
    CONSTRAINT fk_student_grade_component FOREIGN KEY (component_id) REFERENCES grade_components(id) ON DELETE CASCADE,
    CONSTRAINT fk_student_grade_creator FOREIGN KEY (created_by) REFERENCES users(id),
    
    -- Indexes
    INDEX idx_student_subject (student_id, subject_id, academic_year, semester),
    INDEX idx_class_subject (class_id, subject_id),
    INDEX idx_component (component_id),
    
    -- Unique constraint: satu siswa hanya bisa punya satu nilai per komponen per mapel
    UNIQUE KEY unique_student_component (student_id, subject_id, component_id, academic_year, semester),
    
    -- Constraint: score harus 0-100
    CONSTRAINT check_score_range CHECK (score >= 0 AND score <= 100)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Rollback
-- DROP TABLE IF EXISTS student_grades;
