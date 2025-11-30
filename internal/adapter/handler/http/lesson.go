package http

import (
	"time"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type LessonHandler struct {
	svc  port.LessonService
	csvc port.CourseService
}

func NewLessonHandler(service port.LessonService, csv port.CourseService) *LessonHandler {
	return &LessonHandler{
		svc:  service,
		csvc: csv}
}

type VideoRequest struct {
	Id       *string `json:"ïd,omitempty"`
	Title    string  `json:"title"  binding:"required,min=3" `
	VideoUrl string  `json:"content_url"`
	UploadId string  `json:"video_upload_id"`
}
type PdfRequest struct {
	Id     *string `json:"ïd,omitempty"`
	Title  string  `json:"title"  binding:"required,min=3" `
	PdfUrl string  `json:"content_url" binding:"required"`
}
type QuizRequest struct {
	Id          *string `json:"ïd,omitempty"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
}

type NewLessonRequest struct {
	Type     string        `json:"type" binding:"required"`
	Order    int           `json:"order"`
	Duration string        `json:"lesson_duration"`
	Video    *VideoRequest `json:"video"`
	Pdf      *PdfRequest   `json:"pdf"`
	Quiz     *QuizRequest  `json:"quiz"`
}

func (h *LessonHandler) CreateLesson(ctx *gin.Context) {
	var req NewLessonRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			validationError(ctx, err)
			return
		}

		validationError(ctx, err)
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

	course, err := h.csvc.GetCourseIDAndCreatedBy(ctx, parsedCourseID)
	if err != nil {
		handleError(ctx, err)
		return
	}
	if course.CreatedBy != userPayload.UserId {
		validationError(ctx, domain.ErrCreatingLesson)
		return
	}
	if req.Duration != "" {
		_, err = time.ParseDuration(req.Duration)
		if err != nil {
			validationError(ctx, domain.ErrinDurationFormat)
			return
		}

	}

	var video domain.Video
	var pdf domain.Pdf
	var quiz domain.Quiz
	var quizAgg domain.QuizAggregate

	switch req.Type {
	case "video":
		if req.Video == nil {
			validationError(ctx, domain.ErrBadVideoRequest)
			return
		}

		video = domain.Video{
			Id:       uuid.New(),
			VideoUrl: req.Video.VideoUrl,
			Title:    req.Video.Title,
			UploadID: req.Video.UploadId,
		}
	case "pdf":
		if req.Pdf == nil {
			validationError(ctx, domain.ErrBadPdfRequest)
			return
		}
		pdf = domain.Pdf{
			Id:     uuid.New(),
			PdfUrl: req.Pdf.PdfUrl,
			Title:  req.Pdf.Title,
		}
	case "quiz":
		if req.Quiz == nil {

			validationError(ctx, domain.ErrBadQuizRequest)
			return
		}
		quiz = domain.Quiz{

			Id:          uuid.New(),
			Description: req.Quiz.Description,
			Title:       req.Quiz.Title,
		}
		quizAgg = domain.QuizAggregate{
			Quiz: quiz,
		}

	default:
		validationError(ctx, err)
		return
	}

	lesson := domain.Lessons{
		ChapterID:  parsedID,
		Duration:   req.Duration,
		LessonType: req.Type,
		Order:      req.Order,
	}

	lessonAggregate := &domain.LessonAggregate{
		Lessons: lesson,
		Video:   &video,
		Pdf:     &pdf,
		Quiz:    &quizAgg,
	}
	meta := extractMeta(ctx)
	meta.UserID = userPayload.UserId
	newLesson, err := h.svc.Newlesson(ctx, lessonAggregate, &meta)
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

	if newLesson.LessonType == "quiz" {
		resp := createQuizLessonResponse(newLesson)
		handleSuccess(ctx, resp)
		return
	}

	resp := createLessonResponse(newLesson)
	handleSuccess(ctx, resp)

}

type AnswerUpdate struct {
	Id        string `json:"answer_id,omitempty"`
	Answer    string `json:"answer"`
	IsCorrect bool   `json:"is_correct"`
}

type QuestionUpdate struct {
	Id               string         `json:"question_id,omitempty"`
	Title            string         `json:"title"`
	Type             string         `json:"type"`
	Answers          []AnswerUpdate `json:"answers"`
	DeletedAnswersId []string       `json:"deleted_answer_ids,omitempty"`
	Explanation      string         `json:"explanation"`
}

type UpdateQuizRequest struct {
	Id               *string          `json:"quiz_id,omitempty"`
	Title            string           `json:"title"`
	Description      string           `json:"description"`
	TimeLimit        string           `json:"time_limit"`
	PassingScore     float64          `json:"passing_score"`
	Questions        []QuestionUpdate `json:"questions"`
	DeletedQuestions []string         `json:"deleted_questions,omitempty"`
}

type UpdateLessonRequest struct {
	Type     string             `json:"type"`
	Duration string             `json:"lesson_duration"`
	Order    int                `json:"order"`
	Video    *VideoRequest      `json:"video"`
	Pdf      *PdfRequest        `json:"pdf"`
	Quiz     *UpdateQuizRequest `json:"quiz"`
}

type UpdateLessonQuizResponse struct {
	LessonId uuid.UUID          `json:"lesson_id"`
	Quiz     CreateQuizResponse `json:"quiz"`
}

func (lh *LessonHandler) UpdateLesson(ctx *gin.Context) {
	var req UpdateLessonRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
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

	courseID := ctx.Param("id")
	parsedCourseID, err := uuid.Parse(courseID)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	lid := ctx.Param("lesson_id")
	parsedLessonID, err := uuid.Parse(lid)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	//New
	updateLessonAggregate := &domain.UpdateLessonAggregate{
		Id:       parsedLessonID,
		CourseID: parsedCourseID,
		Type:     req.Type,
		Duration: req.Duration,
		Order:    req.Order,
	}
	//New

	switch req.Type {
	case "video":
		if req.Video == nil {
			validationError(ctx, domain.ErrBadVideoRequest)
			return
		}

		//New
		updateLessonAggregate.Video = &domain.Video{
			Title:    req.Video.Title,
			VideoUrl: req.Video.VideoUrl,
			UploadID: req.Video.UploadId,
		}
		//New

	case "pdf":
		if req.Pdf == nil {
			validationError(ctx, domain.ErrBadPdfRequest)
			return
		}

		//New
		updateLessonAggregate.Pdf = &domain.Pdf{
			Title:  req.Pdf.Title,
			PdfUrl: req.Pdf.PdfUrl,
		}
		//New
	case "quiz":
		if req.Quiz == nil {
			validationError(ctx, domain.ErrBadQuizRequest)
			return
		}

		//New
		var updateQuestionAggregate []domain.UpdateQuestionAggregate

		for _, quesReq := range req.Quiz.Questions {
			var updateAnswer []domain.UpdateAnswer

			for _, ansReq := range quesReq.Answers {

				var parsedAnsId uuid.UUID
				//Lets check if this is new answer or not.
				if ansReq.Id == "" {
					parsedAnsId = uuid.Nil
				} else {
					parsedAnsId, err = uuid.Parse(ansReq.Id)
					if err != nil {
						validationError(ctx, domain.ErrInvalidUUID)
						return
					}
				}

				ans := &domain.UpdateAnswer{
					Id:        parsedAnsId,
					Answer:    ansReq.Answer,
					IsCorrect: ansReq.IsCorrect,
				}

				updateAnswer = append(updateAnswer, *ans)
			}

			var parsedQuesId uuid.UUID

			//Lets check if this is new question or not.
			if quesReq.Id == "" {
				parsedQuesId = uuid.Nil
			} else {
				parsedQuesId, err = uuid.Parse(quesReq.Id)
				if err != nil {
					validationError(ctx, domain.ErrInvalidUUID)
					return
				}
			}

			var parsedDeletedAnsIds []uuid.UUID
			for _, ansId := range quesReq.DeletedAnswersId {
				parsedAnsId, err := uuid.Parse(ansId)
				if err != nil {
					validationError(ctx, domain.ErrInvalidUUID)
					return
				}
				parsedDeletedAnsIds = append(parsedDeletedAnsIds, parsedAnsId)
			}

			question := &domain.UpdateQuestionAggregate{
				Id:               parsedQuesId,
				Title:            quesReq.Title,
				Type:             quesReq.Type,
				DeletedAnswersId: parsedDeletedAnsIds,
				Explanation:      quesReq.Explanation,
				Answers:          updateAnswer,
			}

			updateQuestionAggregate = append(updateQuestionAggregate, *question)
		}

		parsedQuizId, err := uuid.Parse(*req.Quiz.Id)
		if err != nil {
			validationError(ctx, domain.ErrInvalidUUID)
			return
		}

		var parsedDeletedQuesIds []uuid.UUID
		for _, Ques := range req.Quiz.DeletedQuestions {
			parsedQues, err := uuid.Parse(Ques)
			if err != nil {
				validationError(ctx, domain.ErrInvalidUUID)
				return
			}
			parsedDeletedQuesIds = append(parsedDeletedQuesIds, parsedQues)
		}

		updateLessonAggregate.Quiz = &domain.UpdateQuizAggregate{
			Id:               parsedQuizId,
			Title:            req.Quiz.Title,
			Description:      req.Quiz.Description,
			TimeLimit:        req.Quiz.TimeLimit,
			PassingScore:     req.Quiz.PassingScore,
			DeletedQuestions: parsedDeletedQuesIds,
			Questions:        updateQuestionAggregate,
		}
		//New

	}
	meta := extractMeta(ctx)
	meta.UserID = userPayload.UserId

	updatedLesson, err := lh.svc.UpdateLesson(ctx, updateLessonAggregate, &meta)
	if err != nil {
		handleError(ctx, err)
		return
	}

	courseDuration, err := lh.csvc.CalculateCourseDuration(ctx, parsedCourseID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	err = lh.csvc.UpdateCourseDuration(ctx, courseDuration, parsedCourseID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	if updateLessonAggregate.Type == "quiz" {
		//Creating the response for quiz
		var quesResp []CreateQuestionResponse

		for _, ques := range updateLessonAggregate.Quiz.Questions {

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

		QuizResp := &CreateQuizResponse{
			Id:           updateLessonAggregate.Quiz.Id,
			LessonId:     updateLessonAggregate.Id,
			Title:        updateLessonAggregate.Quiz.Title,
			Description:  updateLessonAggregate.Quiz.Description,
			TimeLimit:    updateLessonAggregate.Quiz.TimeLimit,
			Order:        updateLessonAggregate.Order,
			PassingScore: updateLessonAggregate.Quiz.PassingScore,
			Questions:    quesResp,
		}

		resp := UpdateLessonQuizResponse{
			LessonId: updateLessonAggregate.Id,
			Quiz:     *QuizResp,
		}

		handleSuccess(ctx, resp)

		return
	}

	resp := updateLessonResponse(updatedLesson)

	handleSuccess(ctx, resp)

}

type LessonPreviewRequest struct {
	LessonID uuid.UUID `json:"lesson_id"`
	Preview  bool      `json:"preview"`
}

func (lh *LessonHandler) UpdateLessonPreview(ctx *gin.Context) {
	var req LessonPreviewRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}
	lid := ctx.Param("lesson_id")

	parsedLessonID, err := uuid.Parse(lid)
	if err != nil {
		validationError(ctx, err)
		return
	}

	err = lh.svc.UpdateLessonPreview(ctx, req.Preview, parsedLessonID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

func (lh *LessonHandler) DeleteLesson(ctx *gin.Context) {

	//var lesson *domain.Lessons

	lid := ctx.Param("lesson_id")
	parsedLessonID, err := uuid.Parse(lid)
	if err != nil {
		validationError(ctx, err)
		return
	}

	cid := ctx.Param("id")
	parsedCourseId, err := uuid.Parse(cid)
	if err != nil {
		validationError(ctx, err)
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
	meta := extractMeta(ctx)
	meta.UserID = userPayload.UserId
	lesson := &domain.Lessons{
		ID: parsedLessonID,
	}

	err = lh.svc.DeleteLesson(ctx, lesson, &meta)

	if err != nil {
		handleError(ctx, err)
		return
	}

	courseDuration, err := lh.csvc.CalculateCourseDuration(ctx, parsedCourseId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	err = lh.csvc.UpdateCourseDuration(ctx, courseDuration, parsedCourseId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

type UpdateLessonOrderRequest struct {
	LessonIDs []uuid.UUID `json:"lesson_ids"`
}

func (lh *LessonHandler) ReorderLesson(ctx *gin.Context) {

	var req UpdateLessonOrderRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	err := lh.svc.UpdateLessonOrder(ctx, req.LessonIDs)
	if err != nil {
		handleError(ctx, err)
		return

	}

	handleSuccess(ctx, nil)

}
