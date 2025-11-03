-- RESET INSERT TABLE
TRUNCATE TABLE users RESTART IDENTITY CASCADE;
TRUNCATE TABLE workouts RESTART IDENTITY CASCADE;
TRUNCATE TABLE exercises RESTART IDENTITY CASCADE;
TRUNCATE TABLE exercise_logs RESTART IDENTITY CASCADE;


-- INSERT INTO users
INSERT INTO users (email, full_name, password, weight, height) 
VALUES 
    ('admin@example.com', 'admin', 'password1', 80, 180),
    ('testing1@example.com', 'testing', 'password2', 83, 175),
    ('testing2@example.com', 'testing user', 'password2', 82.5, 180.5),
    ('testing3@example.com', 'testing user dua', 'password3', 83.5, 185.6),
    ('testing4@example.com', 'testing user tiga', 'password4', 90.2, 190);

-- INSERT INTO workouts
INSERT INTO workouts (user_id, name, description)
VALUES
    (1, 'Latihan Kekuatan', 'Angkat beban 3 kg'),
    (2, 'Yoga', 'Yoga bareng yoga'),
    (3, 'Lari pagi', 'Lari dipagi hari'),
    (4, 'HIIT 20 menit', 'High intensive interval training'),
    (5, 'Peregangan', 'Peregangan ringan sebelum tidur');

-- INSERT INTO exercises
INSERT INTO exercises (workout_id, name, description)
VALUES
    (1, 'Squat', 'Latihan bagian bawah'),
    (1, 'Bench Press', 'Latihan dada utama'),
    (1, 'Deadlift', 'Latihan kekuatan seluruh tubuh'),
    (2, 'Surya namaskar', 'Pose yang menghangatkan tubuh'),
    (2, 'Mukha svanasana', 'Peregangan hamstring dan bahu'),
    (3, 'Pemanasan dinamis', 'Lungee dan high knee'),
    (4, 'Burpees', 'Kombinasi squat, push-up, dan jump'),
    (4, 'Jumping Jacks', 'Latihan kardio ringan'),
    (5, 'Balasana', 'Pose istirahat');

-- INSERT INTO exercises_logs
INSERT INTO exercise_logs (exercise_id, user_id, set_count, rep_count, weight)
VALUES
    (1, 1, 1, 10, 60.00),
    (2, 1, 1, 12, 40.00),
    (2, 1, 2, 10, 45.00),
    (4, 2, 1, 5, 0.00),
    (5, 2, 1, 60, 0.00),
    (1, 3, 1, 5, 80.50),
    (1, 3, 2, 5, 80.50),
    (2, 3, 1, 8, 55.00),
    (2, 3, 2, 6, 60.00);