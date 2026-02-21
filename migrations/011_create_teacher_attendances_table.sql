-- Migration: Create teacher_attendances table
-- Description: Table untuk menyimpan absensi guru (check-in/check-out)

CREATE TABLE IF NOT EXISTS teacher_attendances (
    id INT AUTO_INCREMENT PRIMARY KEY,
    teacher_id INT NOT NULL,
    date DATE NOT NULL,
    check_in_time DATETIME,
    check_out_time DATETIME,
    status ENUM('hadir', 'cuti', 'sakit', 'izin', 'alpa') NOT NULL DEFAULT 'hadir',
    location VARCHAR(255),
    is_late BOOLEAN NOT NULL DEFAULT FALSE,
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    -- Foreign keys
    CONSTRAINT fk_teacher_attendance_teacher FOREIGN KEY (teacher_id) REFERENCES teachers(id) ON DELETE CASCADE,
    
    -- Unique constraint: satu guru hanya bisa absen sekali per hari
    UNIQUE KEY unique_teacher_date (teacher_id, date),
    
    -- Indexes for performance
    INDEX idx_date (date),
    INDEX idx_teacher_date (teacher_id, date),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Rollback
-- DROP TABLE IF EXISTS teacher_attendances;
