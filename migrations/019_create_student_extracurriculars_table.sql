-- Migration: Create student_extracurriculars table
-- Description: Table untuk menyimpan nilai ekstrakurikuler siswa

CREATE TABLE IF NOT EXISTS student_extracurriculars (
    id INT AUTO_INCREMENT PRIMARY KEY,
    student_id INT NOT NULL,
    extracurricular_id INT NOT NULL,
    academic_year VARCHAR(9) NOT NULL DEFAULT '2024/2025',
    semester ENUM('ganjil', 'genap') NOT NULL DEFAULT 'ganjil',
    grade VARCHAR(20),
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    -- Foreign keys
    CONSTRAINT fk_student_ekskul_student FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE,
    CONSTRAINT fk_student_ekskul_ekskul FOREIGN KEY (extracurricular_id) REFERENCES extracurriculars(id) ON DELETE CASCADE,
    
    -- Indexes
    INDEX idx_student_year (student_id, academic_year, semester),
    INDEX idx_extracurricular (extracurricular_id),
    
    -- Unique constraint: satu siswa hanya bisa ikut satu ekskul yang sama satu kali per semester
    UNIQUE KEY unique_student_ekskul (student_id, extracurricular_id, academic_year, semester)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Rollback
-- DROP TABLE IF EXISTS student_extracurriculars;
