package domain

import "github.com/google/uuid"

type QuizEvaluation struct {
	TotalScore int              `json:"total_score"`
	Evaluation []QuesEvaluation `json:"evaluation"`
}

type QuesEvaluation struct {
	QuestionId     uuid.UUID   `json:"question_id"`
	CorrectAnses   []uuid.UUID `json:"correct_ans"`
	SubmittedAnses []uuid.UUID `json:"submitted_ans"`
	Explanation    string      `json:"explanation"`
}
