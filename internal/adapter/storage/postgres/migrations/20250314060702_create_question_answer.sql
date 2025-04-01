-- +goose Up
-- +goose StatementBegin
CREATE TABLE "question" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "title" VARCHAR(255) NOT NULL,
    "type" VARCHAR(50) NOT NULL,
    "explanation" VARCHAR(500) NOT NULL,
    "quiz_id" UUID NOT NULL,
    "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMP,
    CONSTRAINT fk_quiz_question FOREIGN KEY ("quiz_id") REFERENCES "quiz"("id") ON DELETE CASCADE
);

CREATE TABLE "answer" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "answer" VARCHAR(255) NOT NULL,
    "is_correct" BOOLEAN NOT NULL,
    "question_id" UUID NOT NULL,
    "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMP,
    CONSTRAINT fk_question_answer FOREIGN KEY ("question_id") REFERENCES "question"("id") ON DELETE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "question";
DROP TABLE IF EXISTS "answer";
-- +goose StatementEnd
