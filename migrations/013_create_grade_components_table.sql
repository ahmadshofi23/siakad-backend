-- Migration: Create grade_components table
-- Description: Table untuk menyimpan komponen penilaian (UH, UTS, UAS, dll) dengan bobot

CREATE TABLE IF NOT EXISTS grade_components (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    code VARCHAR(20) NOT NULL,
    weight DECIMAL(5,2) NOT NULL DEFAULT 0.00,
    description TEXT,
    academic_year VARCHAR(9) NOT NULL DEFAULT '2024/2025',
    semester ENUM('ganjil', 'genap') NOT NULL DEFAULT 'ganjil',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    -- Indexes
    INDEX idx_academic_year (academic_year, semester),
    INDEX idx_code (code),
    INDEX idx_active (is_active),
    UNIQUE KEY unique_code_year (code, academic_year, semester)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Insert default grade components
INSERT INTO grade_components (name, code, weight, description, academic_year, semester) VALUES
('Penilaian Harian', 'PH', 40.00, 'Nilai ulangan harian/quiz', '2024/2025', 'ganjil'),
('Ujian Tengah Semester', 'UTS', 30.00, 'Nilai ujian tengah semester', '2024/2025', 'ganjil'),
('Ujian Akhir Semester', 'UAS', 30.00, 'Nilai ujian akhir semester', '2024/2025', 'ganjil'),
('Tugas', 'TUGAS', 0.00, 'Nilai tugas (optional, tidak masuk rata-rata)', '2024/2025', 'ganjil'),
('Praktik', 'PRAKTIK', 0.00, 'Nilai praktik (optional, tidak masuk rata-rata)', '2024/2025', 'ganjil');

-- Rollback
-- DROP TABLE IF EXISTS grade_components;
