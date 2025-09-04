package http

import (
	"net/http"
	"time"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type QuizHandler struct {
	svc  port.QuizService
	csvc port.CourseService
}

func NewQuizHandler(service port.QuizService, courseService port.CourseService) *QuizHandler {
	return &QuizHandler{svc: service, csvc: courseService}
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
type CreateQuestionResponse struct {
	QuestionID  uuid.UUID        `json:"question_id"`
	Title       string           `json:"title"`
	Type        string           `json:"type"`
	Explanation string           `json:"explanation"`
	Answers     []AnswerResponse `json:"answers"`
}

func (h *QuizHandler) CreateQuestion(ctx *gin.Context) {
	var req QuestionRequest

	if err := ctx.BindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	qid := ctx.Param("id")
	parseQuizId, err := uuid.Parse(qid)

	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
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

		answers = append(answers, answer)

	}

	questionAggr := domain.QuestionAggregate{
		Question: question,
		Answers:  answers,
	}

	newQuestion, err := h.svc.CreateQuestion(ctx, &questionAggr)

	if err != nil {
		handleError(ctx, err)
		return
	}

	res := createQuestionResponseFromDomain(newQuestion)
	handleSuccess(ctx, res)
}

type CreateQuizRequest struct {
	Id           *string           `json:"ïd,omitempty"`
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	TimeLimit    string            `json:"time_limit"`
	Order        int               `json:"order"`
	PassingScore float64           `json:"passing_score"`
	Questions    []QuestionRequest `json:"questions"`
}

type CreateQuizResponse struct {
	Id           uuid.UUID                `json:"id,omitempty"`
	LessonId     uuid.UUID                `json:"lesson_id,omitempty"`
	Title        string                   `json:"title"`
	Description  string                   `json:"description"`
	TimeLimit    string                   `json:"time_limit"`
	Order        int                      `json:"order"`
	PassingScore float64                  `json:"passing_score"`
	Questions    []CreateQuestionResponse `json:"questions"`
}

func (h *QuizHandler) CreateQuiz(ctx *gin.Context) {
	var req CreateQuizRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			validationError(ctx, err)
			return
		}

		validationError(ctx, err)
		return

	}

	cid := ctx.Param("chapter_id")
	parsedID, err := uuid.Parse(cid)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}
	courseID := ctx.Param("id")
	parsedCourseID, err := uuid.Parse(courseID)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	_, err = time.ParseDuration(req.TimeLimit)
	if err != nil {
		validationError(ctx, domain.ErrinDurationFormat)
		return
	}

	quiz := &domain.Quiz{
		Title:        req.Title,
		Description:  req.Description,
		TimeLimit:    req.TimeLimit,
		PassingScore: req.PassingScore,
	}

	var questions []domain.QuestionAggregate

	for _, ques := range req.Questions {
		question := &domain.Question{
			Title:       ques.Title,
			Type:        ques.Type,
			Explanation: ques.Explanation,
		}

		var answers []domain.Answer

		for _, ans := range ques.Answers {
			answer := &domain.Answer{
				Answer:    ans.Answer,
				IsCorrect: ans.IsCorrect,
			}

			answers = append(answers, *answer)
		}

		questions = append(questions, domain.QuestionAggregate{
			Question: *question,
			Answers:  answers,
		})
	}

	quizAgg := &domain.QuizAggregate{
		Quiz:      *quiz,
		Order:     req.Order,
		Questions: questions,
	}

	quizAgg, err = h.svc.CreateQuiz(ctx, quizAgg, parsedID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	courseDuration, err := h.csvc.CalculateCourseDuration(ctx, parsedCourseID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	err = h.csvc.UpdateCourseDuration(ctx, courseDuration, parsedCourseID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	//Creating the response
	var quesResp []CreateQuestionResponse

	for _, ques := range quizAgg.Questions {

		var answers []AnswerResponse

		for _, ans := range ques.Answers {
			newAns := &AnswerResponse{
				AnsId:     ans.Id,
				Answer:    ans.Answer,
				IsCorrect: ans.IsCorrect,
			}

			answers = append(answers, *newAns)
		}

		newQues := &CreateQuestionResponse{
			QuestionID:  ques.Id,
			Title:       ques.Title,
			Explanation: ques.Explanation,
			Type:        ques.Type,
			Answers:     answers,
		}

		quesResp = append(quesResp, *newQues)
	}

	resp := &CreateQuizResponse{
		Id:           quizAgg.Quiz.Id,
		LessonId:     quizAgg.LessonID,
		Title:        quizAgg.Quiz.Title,
		Description:  quizAgg.Quiz.Description,
		TimeLimit:    quizAgg.Quiz.TimeLimit,
		Order:        quizAgg.Order,
		PassingScore: quizAgg.Quiz.PassingScore,
		Questions:    quesResp,
	}

	handleSuccess(ctx, resp)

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
		validationError(ctx, err)
		return
	}

	quesId := ctx.Param("ques_id")
	parseQuesId, err := uuid.Parse(quesId)

	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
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
				validationError(ctx, domain.ErrInvalidUUID)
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
				validationError(ctx, domain.ErrInvalidUUID)
				return
			}

			parsedAnswerids = append(parsedAnswerids, parseId)
		}
	}

	// add parameter in UpdateQuestion to have array of deleted answers.
	updatedQuestion, err := h.svc.UpdateQuestion(ctx, &questionAggr, parsedAnswerids)

	if err != nil {
		handleError(ctx, err)
		return
	}

	newAnswers, err := h.svc.AddAnswersToQuestion(ctx, new_answers, parseQuesId)

	if err != nil {
		handleError(ctx, err)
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
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	err = h.svc.DeleteQuestionById(ctx, parseQuesId)

	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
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
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	// The following is for userID from authorization token (Bearer)
	payload, exists := ctx.Get(authorizationPayloadKey)

	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userID, err := uuid.Parse(userPayload.UserId.String())

	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	var req InsertQuizAnswersRequest

	if err := ctx.BindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}
	var QuestionAnswers []domain.QuestionAnswerIds
	var QuestionAnswer domain.QuestionAnswerIds

	for _, i := range req.SubmittedAnswers {

		QuesId, err := uuid.Parse(i.QuestionId)

		if err != nil {
			validationError(ctx, domain.ErrInvalidUUID)
			return
		}

		var ansIds []uuid.UUID

		for _, a := range i.AnswerIds {
			ansId, err := uuid.Parse(a)

			if err != nil {
				validationError(ctx, domain.ErrInvalidUUID)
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
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	handleSuccess(ctx, InsertedStudentAnswers)
}

func (h *QuizHandler) QuizScoring(ctx *gin.Context) {
	quizId := ctx.Param("id")

	parseQuizId, err := uuid.Parse(quizId)

	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	payload, exists := ctx.Get(authorizationPayloadKey)

	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}
	evaluation, err := h.svc.QuizScoring(ctx, userPayload.UserId, parseQuizId)

	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, evaluation)
}
