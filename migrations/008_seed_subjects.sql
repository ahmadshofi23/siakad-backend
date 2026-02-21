-- Seed default subjects
INSERT IGNORE INTO subjects (code, name, category, kkm, hours_per_week, curriculum) VALUES
('MTK', 'Matematika', 'wajib', 70.00, 6, 'K13'),
('IPA', 'Ilmu Pengetahuan Alam', 'wajib', 70.00, 5, 'K13'),
('IPS', 'Ilmu Pengetahuan Sosial', 'wajib', 70.00, 4, 'K13'),
('BI', 'Bahasa Indonesia', 'wajib', 70.00, 6, 'K13'),
('PAI', 'Pendidikan Agama Islam', 'wajib', 75.00, 3, 'K13'),
('PJOK', 'Pendidikan Jasmani Olahraga dan Kesehatan', 'wajib', 70.00, 4, 'K13'),
('SBDP', 'Seni Budaya dan Prakarya', 'wajib', 70.00, 4, 'K13'),
('PKN', 'Pendidikan Kewarganegaraan', 'wajib', 75.00, 3, 'K13');
