-- +goose Up
-- +goose StatementBegin
CREATE TABLE "student_answers" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "student_id" UUID NOT NULL,
    "quiz_id" UUID NOT NULL,
    "question_id" UUID NOT NULL,
    "answer_id" UUID NOT NULL,
    CONSTRAINT "fk_student_play"
        FOREIGN KEY (student_id)
        REFERENCES users (id)
        ON DELETE CASCADE,
    CONSTRAINT "fk_quiz_play"
        FOREIGN KEY (quiz_id)
        REFERENCES quiz (id)
        ON DELETE CASCADE,
    CONSTRAINT "fk_question_play"
        FOREIGN KEY (question_id)
        REFERENCES question (id)
        ON DELETE CASCADE,
    CONSTRAINT "fk_answer_play"
        FOREIGN KEY (answer_id)
        REFERENCES answer (id)
        ON DELETE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE "student_answers";
-- +goose StatementEnd
