-- Migration: Add score breakdown columns to final_grades table
-- Description: Menambahkan kolom untuk nilai PH, UTS, UAS ke tabel final_grades

ALTER TABLE final_grades 
ADD COLUMN daily_score DECIMAL(5,2) DEFAULT NULL COMMENT 'Nilai Penilaian Harian (PH)' AFTER subject_id,
ADD COLUMN midterm_score DECIMAL(5,2) DEFAULT NULL COMMENT 'Nilai Ujian Tengah Semester (UTS)' AFTER daily_score,
ADD COLUMN final_exam_score DECIMAL(5,2) DEFAULT NULL COMMENT 'Nilai Ujian Akhir Semester (UAS)' AFTER midterm_score;

-- Rollback
-- ALTER TABLE final_grades 
-- DROP COLUMN daily_score,
-- DROP COLUMN midterm_score,
-- DROP COLUMN final_exam_score;
