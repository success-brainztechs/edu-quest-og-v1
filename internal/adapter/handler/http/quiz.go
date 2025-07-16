package http

import (
	"fmt"
	"net/http"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type QuizHandler struct {
	svc port.QuizService
}

func NewQuizHandler(service port.QuizService) *QuizHandler {
	return &QuizHandler{svc: service}
}

type AnswerRequest struct {
	Answer    string `json:"answer"`
	IsCorrect bool   `json:"is_correct"`
}

type AnswerResponse struct {
	AnsId     uuid.UUID `json:"answer_id"`
	Answer    string    `json:"answer"`
	IsCorrect bool      `json:"is_correct"`
}

type QuestionRequest struct {
	Title       string          `json:"title"`
	Type        string          `json:"type"`
	Answers     []AnswerRequest `json:"answers"`
	Explanation string          `json:"explanation"`
}

func (h *QuizHandler) CreateQuestion(ctx *gin.Context) {
	var req QuestionRequest

	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// fmt.Println("QUESTION REQUEST ", req)

	qid := ctx.Param("id")
	parseQuizId, err := uuid.Parse(qid)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	question := domain.Question{
		Title:       req.Title,
		Type:        req.Type,
		QuizId:      parseQuizId,
		Explanation: req.Explanation,
	}

	var answers []domain.Answer
	var answer domain.Answer

	for _, ans := range req.Answers {
		answer.Answer = ans.Answer
		answer.IsCorrect = ans.IsCorrect

		// fmt.Println("THIS ANSWER IS APPENDED: ", answer)
		answers = append(answers, answer)

	}
	// fmt.Println("LETS CROSSCHECK ANSWERS: ", &answers)

	questionAggr := domain.QuestionAggregate{
		Question: question,
		Answers:  answers,
	}

	newQuestion, err := h.svc.CreateQuestion(ctx, &questionAggr)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var ans AnswerResponse
	var anses []AnswerResponse

	for _, a := range newQuestion.Answers {
		ans.AnsId = a.Id
		ans.Answer = a.Answer
		ans.IsCorrect = a.IsCorrect
		anses = append(anses, ans)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"question_id": newQuestion.Id,
		"answers":     anses,
		"message":     "Question Created Successfully",
	})

}

type AnswerUpdateRequest struct {
	Id        string `json:"answer_id"`
	Answer    string `json:"answer"`
	IsCorrect bool   `json:"is_correct"`
}

type QuestionUpdateRequest struct {
	Title            string                `json:"title"`
	Type             string                `json:"type"`
	Answers          []AnswerUpdateRequest `json:"answers"`
	DeletedAnswerIds []string              `json:"deleted_answer_ids"`
	Explanation      string                `json:"explanation"`
}

func (h *QuizHandler) UpdateQuestion(ctx *gin.Context) {
	var req QuestionUpdateRequest

	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	quesId := ctx.Param("ques_id")
	parseQuesId, err := uuid.Parse(quesId)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format in ques_id"})
		return
	}

	question := domain.Question{
		Id:          parseQuesId,
		Title:       req.Title,
		Type:        req.Type,
		Explanation: req.Explanation,
	}

	var old_answers []domain.Answer
	var answer domain.Answer

	var new_answers []domain.Answer

	for _, ans := range req.Answers {

		var parseAnsId uuid.UUID

		if ans.Id == "" {
			parseAnsId = uuid.Nil
		} else {
			parseId, err := uuid.Parse(ans.Id)

			parseAnsId = parseId

			if err != nil {
				ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
				return
			}
		}

		answer.Id = parseAnsId
		answer.Answer = ans.Answer
		answer.IsCorrect = ans.IsCorrect

		if answer.Id == uuid.Nil {
			new_answers = append(new_answers, answer)
		} else {
			old_answers = append(old_answers, answer)
		}

	}

	questionAggr := domain.QuestionAggregate{
		Question: question,
		Answers:  old_answers,
	}

	var parsedAnswerids []uuid.UUID

	if req.DeletedAnswerIds != nil {
		for _, ans_id := range req.DeletedAnswerIds {
			parseId, err := uuid.Parse(ans_id)

			if err != nil {
				ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
				return
			}

			parsedAnswerids = append(parsedAnswerids, parseId)
		}
	}

	// add parameter in UpdateQuestion to have array of deleted answers.
	updatedQuestion, err := h.svc.UpdateQuestion(ctx, &questionAggr, parsedAnswerids)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	newAnswers, err := h.svc.AddAnswersToQuestion(ctx, new_answers, parseQuesId)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var ans AnswerResponse
	var anses []AnswerResponse

	for _, a := range updatedQuestion.Answers {
		ans.AnsId = a.Id
		ans.Answer = a.Answer
		ans.IsCorrect = a.IsCorrect
		anses = append(anses, ans)
	}

	for _, a := range newAnswers {
		ans.AnsId = a.Id
		ans.Answer = a.Answer
		ans.IsCorrect = a.IsCorrect
		anses = append(anses, ans)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"question_id": updatedQuestion.Id,
		"answers":     anses,
		"message":     "Question Updated Successfully",
	})
}

func (h *QuizHandler) DeleteQuestionById(ctx *gin.Context) {
	qid := ctx.Param("ques_id")

	parseQuesId, err := uuid.Parse(qid)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	err = h.svc.DeleteQuestionById(ctx, parseQuesId)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "could not delete question"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Question deleted",
	})
}

type QuestionsAnswers struct {
	QuestionId string   `json:"question_id"`
	AnswerIds  []string `json:"answer_ids"`
}

type InsertQuizAnswersRequest struct {
	SubmittedAnswers []QuestionsAnswers `json:"submitted_answers"`
}

func (h *QuizHandler) InsertQuizAnswers(ctx *gin.Context) {
	quizId := ctx.Param("id")

	parseQuizId, err := uuid.Parse(quizId)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	// The following is for userID from authorization token (Bearer)
	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization payload"})
		return
	}
	userID, err := uuid.Parse(userPayload.UserId.String())

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	var req InsertQuizAnswersRequest

	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fmt.Println("DO I GET HERE ?")
	var QuestionAnswers []domain.QuestionAnswerIds
	var QuestionAnswer domain.QuestionAnswerIds

	for _, i := range req.SubmittedAnswers {

		QuesId, err := uuid.Parse(i.QuestionId)

		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
			return
		}

		var ansIds []uuid.UUID

		for _, a := range i.AnswerIds {
			ansId, err := uuid.Parse(a)

			if err != nil {
				ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
				return
			}

			ansIds = append(ansIds, ansId)
		}

		QuestionAnswer.QuestionId = QuesId
		QuestionAnswer.AnswerIds = ansIds

		QuestionAnswers = append(QuestionAnswers, QuestionAnswer)
	}

	InsertedStudentAnswers, err := h.svc.InsertQuizAnswers(ctx, userID, parseQuizId, QuestionAnswers)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message":       "Submission recorded",
		"inserted_data": InsertedStudentAnswers,
	})
}

func (h *QuizHandler) QuizScoring(ctx *gin.Context) {
	quizId := ctx.Param("id")

	parseQuizId, err := uuid.Parse(quizId)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	// The following is for userID from authorization token (Bearer)
	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization payload"})
		return
	}
	// userID, err := uuid.Parse(userPayload.UserId.String())

	// if err != nil {
	// 	ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
	// 	return
	// }

	evaluation, err := h.svc.QuizScoring(ctx, userPayload.UserId, parseQuizId)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err})
		return
	}

	ctx.JSON(http.StatusOK, evaluation)
}
