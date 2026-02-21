-- Migration: Create extracurriculars table
-- Description: Table untuk menyimpan master data ekstrakurikuler

CREATE TABLE IF NOT EXISTS extracurriculars (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    category VARCHAR(50),
    description TEXT,
    teacher_id INT,
    schedule VARCHAR(100),
    max_participants INT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    -- Foreign keys
    CONSTRAINT fk_extracurricular_teacher FOREIGN KEY (teacher_id) REFERENCES teachers(id) ON DELETE SET NULL,
    
    -- Indexes
    INDEX idx_category (category),
    INDEX idx_active (is_active),
    INDEX idx_teacher (teacher_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Insert sample extracurriculars
INSERT INTO extracurriculars (name, category, description, schedule, max_participants) VALUES
('Pramuka', 'Kepanduan', 'Kegiatan kepramukaan', 'Sabtu, 14:00-16:00', 50),
('Tari Tradisional', 'Seni & Budaya', 'Seni tari daerah', 'Rabu, 15:00-17:00', 30),
('Futsal', 'Olahraga', 'Olahraga futsal', 'Jumat, 15:00-17:00', 20),
('Bahasa Inggris', 'Akademik', 'English conversation club', 'Selasa, 14:00-15:30', 25),
('Robotika', 'Sains & Teknologi', 'Pemrograman dan robotika', 'Kamis, 14:00-16:00', 15);

-- Rollback
-- DROP TABLE IF EXISTS extracurriculars;
