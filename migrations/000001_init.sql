CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('teacher', 'student')),
    display_name TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS classes (
    id BIGSERIAL PRIMARY KEY,
    teacher_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS class_members (
    class_id BIGINT NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    student_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (class_id, student_id)
);

CREATE TABLE IF NOT EXISTS homeworks (
    id BIGSERIAL PRIMARY KEY,
    class_id BIGINT NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    teacher_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    deadline TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS submissions (
    id BIGSERIAL PRIMARY KEY,
    homework_id BIGINT NOT NULL REFERENCES homeworks(id) ON DELETE CASCADE,
    student_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content TEXT NOT NULL DEFAULT '',
    attachment_url TEXT NOT NULL DEFAULT '',
    version INT NOT NULL DEFAULT 1,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    score NUMERIC(5,2),
    grade_comment TEXT NOT NULL DEFAULT '',
    graded_by BIGINT REFERENCES users(id),
    graded_at TIMESTAMPTZ,
    UNIQUE (homework_id, student_id)
);

CREATE TABLE IF NOT EXISTS submission_history (
    id BIGSERIAL PRIMARY KEY,
    submission_id BIGINT NOT NULL REFERENCES submissions(id) ON DELETE CASCADE,
    version INT NOT NULL,
    content TEXT NOT NULL DEFAULT '',
    attachment_url TEXT NOT NULL DEFAULT '',
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (submission_id, version)
);

CREATE INDEX IF NOT EXISTS idx_homeworks_class_deadline ON homeworks (class_id, deadline);
CREATE INDEX IF NOT EXISTS idx_submissions_homework_score ON submissions (homework_id, score);
CREATE INDEX IF NOT EXISTS idx_submission_history_submission ON submission_history (submission_id, version);

INSERT INTO users (username, password_hash, role, display_name)
VALUES
    ('teacher', '$2y$10$Oq1MgkLtylia1Wy685XFeuNu8NL5cxOmER.cMldU/BCIO1RXTgDrG', 'teacher', 'Demo Teacher'),
    ('student', '$2y$10$o5QpxAL/iFWGgkZ42lDsa.QfbW5Q5k1D8s6zmCLbWvFV37iyYhbpe', 'student', 'Demo Student'),
    ('student2', '$2y$10$0CxizPnaDYFGI7wm8BPAWe40Se5aOrjldtO.J7sy/x2fxslLU8/fi', 'student', 'Second Student')
ON CONFLICT (username) DO NOTHING;
