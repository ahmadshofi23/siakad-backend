-- Migration: Create student_attendances table
-- Description: Table untuk menyimpan absensi siswa harian

CREATE TABLE IF NOT EXISTS student_attendances (
    id INT AUTO_INCREMENT PRIMARY KEY,
    student_id INT NOT NULL,
    class_id INT NOT NULL,
    date DATE NOT NULL,
    status ENUM('hadir', 'sakit', 'izin', 'alpa') NOT NULL DEFAULT 'hadir',
    time_in TIME,
    is_late BOOLEAN NOT NULL DEFAULT FALSE,
    notes TEXT,
    created_by INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    -- Foreign keys
    CONSTRAINT fk_student_attendance_student FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE,
    CONSTRAINT fk_student_attendance_class FOREIGN KEY (class_id) REFERENCES classes(id) ON DELETE CASCADE,
    CONSTRAINT fk_student_attendance_creator FOREIGN KEY (created_by) REFERENCES users(id),
    
    -- Unique constraint: satu siswa hanya bisa absen sekali per hari
    UNIQUE KEY unique_student_date (student_id, date),
    
    -- Indexes for performance
    INDEX idx_date (date),
    INDEX idx_class_date (class_id, date),
    INDEX idx_student_date_range (student_id, date),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Rollback
-- DROP TABLE IF EXISTS student_attendances;
