-- +goose Up
-- +goose StatementBegin

CREATE INDEX IF NOT EXISTS idx_users_email ON users(username);


CREATE INDEX IF NOT EXISTS idx_courses_category ON courses(category_id);

CREATE INDEX IF NOT EXISTS idx_courses_deleted_at ON courses(deleted_at);

CREATE INDEX IF NOT EXISTS idx_profile_user_id ON profile(user_id);
CREATE INDEX IF NOT EXISTS idx_instructor_profile_profile_id ON instructor_profile(profile_id);
CREATE INDEX IF NOT EXISTS idx_users_role_id ON users(role_id);

CREATE INDEX IF NOT EXISTS idx_courses_created_by ON courses(created_by);
CREATE INDEX IF NOT EXISTS idx_chapters_course_id ON chapters(course_id);
CREATE INDEX IF NOT EXISTS idx_lessons_chapter_id ON lessons(chapter_id);
CREATE INDEX IF NOT EXISTS idx_lessons_video_id ON lessons(video_id);
CREATE INDEX IF NOT EXISTS idx_lessons_pdf_id ON lessons(pdf_id);
CREATE INDEX IF NOT EXISTS idx_lessons_quiz_id ON lessons(quiz_id);
CREATE INDEX IF NOT EXISTS idx_quiz_lesson_id ON quiz(lesson_id);
CREATE INDEX IF NOT EXISTS idx_question_quiz_id ON question(quiz_id);
CREATE INDEX IF NOT EXISTS idx_answer_question_id ON answer(question_id);
CREATE INDEX IF NOT EXISTS idx_enrollments_user_id ON enrollments(user_id);
CREATE INDEX IF NOT EXISTS idx_enrollments_course ON enrollments(course_id);
CREATE INDEX IF NOT EXISTS idx_user_course_progress_user_course ON user_course_progress(user_id, course_id);
CREATE INDEX IF NOT EXISTS idx_user_lesson_progress_user_lesson ON user_lesson_progress(user_id, lesson_id);
CREATE INDEX IF NOT EXISTS idx_chapters_course_order ON chapters(course_id, chapter_order);
CREATE INDEX IF NOT EXISTS idx_lessons_chapter_order ON lessons(chapter_id, lesson_order);
CREATE INDEX IF NOT EXISTS idx_courses_status_created ON courses(status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_session_bookings_tutor ON session_bookings(tutor_id);
CREATE INDEX IF NOT EXISTS idx_session_bookings_student ON session_bookings(student_id);
CREATE INDEX IF NOT EXISTS idx_session_bookings_status_date ON session_bookings(status, booked_date);
CREATE INDEX IF NOT EXISTS idx_withdrawals_instructor ON withdrawal_requests(instructor_profile_id);
CREATE INDEX IF NOT EXISTS idx_withdrawals_status ON withdrawal_requests(status);
CREATE INDEX IF NOT EXISTS idx_ratings_user ON ratings(user_id);
CREATE INDEX IF NOT EXISTS idx_ratings_course ON ratings(course_id);


-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_ratings_course;
DROP INDEX IF EXISTS idx_ratings_user;
DROP INDEX IF EXISTS idx_withdrawals_status;
DROP INDEX IF EXISTS idx_withdrawals_instructor;
DROP INDEX IF EXISTS idx_session_bookings_status_date;
DROP INDEX IF EXISTS idx_session_bookings_student;
DROP INDEX IF EXISTS idx_session_bookings_tutor;
DROP INDEX IF EXISTS idx_courses_status_created;
DROP INDEX IF EXISTS idx_lessons_chapter_order;
DROP INDEX IF EXISTS idx_chapters_course_order;
DROP INDEX IF EXISTS idx_user_lesson_progress_user_lesson;
DROP INDEX IF EXISTS idx_user_course_progress_user_course;
DROP INDEX IF EXISTS idx_enrollments_course;
DROP INDEX IF EXISTS idx_enrollments_user_id;
DROP INDEX IF EXISTS idx_answer_question_id;
DROP INDEX IF EXISTS idx_question_quiz_id;
DROP INDEX IF EXISTS idx_quiz_lesson_id;
DROP INDEX IF EXISTS idx_lessons_quiz_id;
DROP INDEX IF EXISTS idx_lessons_pdf_id;
DROP INDEX IF EXISTS idx_lessons_video_id;
DROP INDEX IF EXISTS idx_lessons_chapter_id;
DROP INDEX IF EXISTS idx_chapters_course_id;
DROP INDEX IF EXISTS idx_courses_created_by;
DROP INDEX IF EXISTS idx_users_role_id;
DROP INDEX IF EXISTS idx_instructor_profile_profile_id;
DROP INDEX IF EXISTS idx_profile_user_id;
DROP INDEX IF EXISTS idx_courses_deleted_at;
DROP INDEX IF EXISTS idx_courses_instructor;
DROP INDEX IF EXISTS idx_courses_category;
DROP INDEX IF EXISTS idx_users_email;
-- +goose StatementEnd