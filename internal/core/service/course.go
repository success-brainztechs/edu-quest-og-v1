package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type CourseService struct {
	repo                port.CourseRepository
	enrollmentService   port.EnrollmentService
	AwsService          port.AwsService
	RatingService       port.RatingsRepository
	chapterRepo         port.ChaptersRepository
	lessonRepo          port.LessonRepository
	quizRepo            port.QuizRepository
	auditService        port.AuditService
	notificationService port.NotificationService
}

func NewCourseService(
	repo port.CourseRepository,
	eservice port.EnrollmentService,
	Awssvc port.AwsService,
	ratingService port.RatingsRepository,
	chapterRepo port.ChaptersRepository,
	lessonRepo port.LessonRepository,
	quizRepo port.QuizRepository,
	auditService port.AuditService,
	notifService port.NotificationService,
) *CourseService {
	return &CourseService{
		repo:                repo,
		enrollmentService:   eservice,
		AwsService:          Awssvc,
		RatingService:       ratingService,
		chapterRepo:         chapterRepo,
		lessonRepo:          lessonRepo,
		quizRepo:            quizRepo,
		auditService:        auditService,
		notificationService: notifService,
	}
}

func (s *CourseService) RegisterCourse(ctx context.Context, c *domain.CourseAggegate, meta *domain.Meta) (*domain.CourseAggegate, error) {

	exists, err := s.repo.IsCourseTitleExists(ctx, c.Courses.CourseTitle, c.Courses.CreatedBy)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrCourseExists
	}

	c.Courses.ID = uuid.New()
	now := time.Now()

	c.Courses.CreatedAt = now
	c.Courses.UpdatedAt = now

	id, err := s.repo.GetCategoryIdByCategoryName(ctx, c.CourseCategory.Name)

	if err != nil {
		return nil, domain.ErrDataNotFound
	}

	c.Courses.Category = id

	course, err := s.repo.CreateCourse(ctx, c)
	if err != nil {
		return nil, err
	}
	afterMap, err := StructToMap(course)
	if err != nil {
		return nil, err
	}

	audit := &domain.AuditLog{
		ActorId:    c.CreatedBy,
		ActorRole:  "Instructor",
		EntityType: "courses",
		EntityId:   course.ID,
		Action:     "course.create",
		OccurredAt: time.Now(),
		IpAddress:  meta.IPAddress,
		UserAgent:  meta.UserAgent,
		DiffJson: map[string]any{
			"before": nil,
			"after":  afterMap,
		},
	}
	err = s.auditService.CreateAudit(ctx, audit)
	if err != nil {
		return nil, err
	}
	return course, nil

}

func (s *CourseService) GetCourse(ctx context.Context, c *domain.Courses) ([]domain.CourseListAggregate, error) {

	received_courses, err := s.repo.GetCourse(ctx, c)
	if err != nil {
		return nil, err
	}

	var CoursesAggregate []domain.CourseListAggregate

	for _, course := range received_courses {
		student_count, err := s.enrollmentService.GetCountOfEnrolledStudent(ctx, course.ID)
		if err != nil {
			return nil, err
		}

		courseAggregate := domain.CourseListAggregate{
			Courses: *course,
			Count:   student_count,
		}

		CoursesAggregate = append(CoursesAggregate, courseAggregate)
	}

	return CoursesAggregate, nil

}

func (s *CourseService) UpdateCourse(ctx context.Context, c *domain.Courses, courseCategory string, meta *domain.Meta) (*domain.Courses, error) {

	id, err := s.repo.GetCategoryIdByCategoryName(ctx, courseCategory)
	if err != nil {
		return nil, errors.New("error Fetching category Name")
	}

	c.Category = id

	existingCourse, err := s.repo.GetCourseByID(ctx, c.ID)

	if err != nil {
		if errors.Is(err, domain.ErrDataNotFound) {
			return nil, err
		}
		return nil, err
	}

	emptyData := c.Category == uuid.Nil &&
		c.CoverImage == "" &&
		c.CourseTitle == "" &&
		c.CourseLevel == ""

	if emptyData {
		return nil, errors.New("empty Data")
	}

	c.ID = existingCourse.ID

	updatedCourse, err := s.repo.UpdateCourse(ctx, c)
	if err != nil {
		return nil, err
	}

	beforeMap, err := StructToMap(existingCourse)
	if err != nil {
		return nil, err
	}
	afterMap, err := StructToMap(updatedCourse)
	if err != nil {
		return nil, err
	}

	diff := ComputeDiff(beforeMap, afterMap)
	if diff != nil {
		audit := &domain.AuditLog{
			ActorId:    updatedCourse.CreatedBy,
			ActorRole:  "Instructor",
			EntityType: "courses",
			EntityId:   updatedCourse.ID,
			Action:     "course.update",

			OccurredAt: time.Now(),
			IpAddress:  meta.IPAddress,
			UserAgent:  meta.UserAgent,
			DiffJson:   diff,
		}
		err = s.auditService.CreateAudit(ctx, audit)
		if err != nil {
			return nil, err
		}
	}
	return updatedCourse, nil

}

func (s *CourseService) AssistNewLessonInsertion(ctx context.Context, lesson *domain.UpdateLessonAggregate, chapterId uuid.UUID) (*domain.UpdateLessonAggregate, error) {

	if lesson.Type == "quiz" {
		quiz := &domain.Quiz{
			Title:        lesson.Quiz.Title,
			Description:  lesson.Quiz.Description,
			TimeLimit:    lesson.Quiz.TimeLimit,
			PassingScore: lesson.Quiz.PassingScore,
		}

		var questions []domain.QuestionAggregate

		for _, ques := range lesson.Quiz.Questions {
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
			Order:     lesson.Order,
			Questions: questions,
		}

		exists, err := s.lessonRepo.IsLessonTitleExist(ctx, quizAgg.Quiz.Title, chapterId)
		if err != nil {
			return nil, errors.New("error while checking if quiz with same title exists")
		}
		if exists {
			return nil, domain.ErrSameLesson
		}

		newQuiz, err := s.quizRepo.CreateQuiz(ctx, quizAgg, chapterId)
		if err != nil {
			return nil, errors.New("error while creating quiz")
		}

		lesson.Quiz.Id = newQuiz.Id
	} else {
		//For Video and pdf we do it differently
		var video domain.Video
		var pdf domain.Pdf
		switch lesson.Type {
		case "video":
			video = domain.Video{
				Id:       uuid.New(),
				VideoUrl: lesson.Video.VideoUrl,
				Title:    lesson.Video.Title,
				UploadID: lesson.Video.UploadID,
			}
			lesson.Video.Id = video.Id
		case "pdf":
			pdf = domain.Pdf{
				Id:     uuid.New(),
				PdfUrl: lesson.Pdf.PdfUrl,
				Title:  lesson.Pdf.Title,
			}
			lesson.Pdf.Id = pdf.Id
		}

		newLesson := domain.Lessons{
			ChapterID:  chapterId,
			Duration:   lesson.Duration,
			LessonType: lesson.Type,
			Order:      lesson.Order,
		}

		lessonAggregate := &domain.LessonAggregate{
			Lessons: newLesson,
			Video:   &video,
			Pdf:     &pdf,
		}

		lessonAggregate.ID = uuid.New()
		lessonAggregate.CreatedAt = time.Now()
		lessonAggregate.UpdatedAt = time.Now()

		var title string

		switch lessonAggregate.LessonType {
		case "video":
			title = lessonAggregate.Video.Title
		case "pdf":
			title = lessonAggregate.Pdf.Title

		default:
			return nil, errors.New("invalid lesson type")
		}

		exists, err := s.lessonRepo.IsLessonTitleExist(ctx, title, lessonAggregate.ChapterID)
		if err != nil {
			return nil, errors.New("error while checking if this lesson title exist")
		}
		if exists {
			return nil, domain.ErrSameLesson
		}
		created_lesson, err := s.lessonRepo.CreateLesson(ctx, lessonAggregate)
		if err != nil {
			return nil, errors.New("error when creating new lesson in chapter update")
		}

		lesson.Id = created_lesson.ID
	}

	return lesson, nil
}

func (s *CourseService) AssistOldLessonUpdation(ctx context.Context, lesson *domain.UpdateLessonAggregate, chapterId uuid.UUID) (*domain.UpdateLessonAggregate, error) {
	_, err := s.lessonRepo.GetLessonsByID(ctx, lesson.Id)
	if err != nil {
		if errors.Is(err, domain.ErrDataNotFound) {
			return nil, err
		}
		return nil, err
	}
	err = s.lessonRepo.UpdateLessonUpdatedAt(ctx, lesson.Id)
	if err != nil {
		return nil, err
	}
	err = s.repo.UpdateCourseUpdatedAt(ctx, lesson.CourseID)
	if err != nil {
		return nil, err
	}

	switch lesson.Type {
	case "pdf":
		lesson_pdf, err := s.lessonRepo.GetPdfByLessonId(ctx, lesson.Id)
		if err != nil {
			return nil, err
		}

		lesson.Pdf.Id = lesson_pdf.Id

		updatedLessonPdf, err := s.lessonRepo.UpdatePdf(ctx, lesson.Pdf)
		if err != nil {
			return nil, err
		}

		err = s.lessonRepo.UpdateLessonDuration(ctx, lesson.Duration, lesson.Id)
		if err != nil {
			return nil, err
		}

		err = s.lessonRepo.UpdateOldLessonOrder(ctx, lesson.Order, lesson.Id)
		if err != nil {
			return nil, err
		}

		lesson.Pdf = updatedLessonPdf

	case "video":
		lesson_video, err := s.lessonRepo.GetVideoByLessonId(ctx, lesson.Id)
		if err != nil {
			return nil, err
		}

		lesson.Video.Id = lesson_video.Id
		if lesson.Video.VideoUrl == "" && lesson.Video.UploadID != "" {
			lesson.Video.AssetID = lesson_video.AssetID
			lesson.Video.PlaybackID = lesson_video.PlaybackID
		}

		updatedLessonVideo, err := s.lessonRepo.UpdateVideo(ctx, lesson.Video)
		if err != nil {
			return nil, err
		}

		err = s.lessonRepo.UpdateLessonDuration(ctx, lesson.Duration, lesson.Id)
		if err != nil {
			return nil, err
		}

		err = s.lessonRepo.UpdateOldLessonOrder(ctx, lesson.Order, lesson.Id)
		if err != nil {
			return nil, err
		}

		lesson.Video = updatedLessonVideo

	case "quiz":
		lesson_quiz, err := s.lessonRepo.GetQuizByLessonId(ctx, lesson.Id)
		if err != nil {
			if errors.Is(err, domain.ErrDataNotFound) {
				return nil, err
			}
			return nil, err
		}
		emptyData := lesson_quiz.Description == "" &&
			lesson_quiz.Title == ""

		if emptyData {
			return nil, errors.New("empty quiz data")
		}

		lesson.Quiz.Id = lesson_quiz.Id
		updatedLessonQuiz, err := s.lessonRepo.UpdateQuiz(ctx, lesson.Quiz)
		if err != nil {
			return nil, err
		}

		lesson.Quiz.Id = updatedLessonQuiz.Id
		for i := range lesson.Quiz.Questions {
			if lesson.Quiz.Questions[i].Id == uuid.Nil {
				_, err := s.lessonRepo.CreateQuestion(ctx, &lesson.Quiz.Questions[i], lesson.Quiz.Id)
				if err != nil {
					return nil, err
				}

			} else {
				_, err := s.lessonRepo.UpdateQuestion(ctx, &lesson.Quiz.Questions[i], lesson.Quiz.Id)
				if err != nil {
					return nil, err
				}
			}
		}

		err = s.lessonRepo.UpdateOldLessonOrder(ctx, lesson.Order, lesson.Id)
		if err != nil {
			return nil, err
		}

	default:
		return nil, err
	}

	return lesson, err
}

func (s *CourseService) UpdateAllCourseChapters(ctx context.Context, allChapterAggregate *domain.UpdateCourseContentAggregate, userId uuid.UUID) (*domain.UpdateCourseContentAggregate, error) {
	for _, chapter := range allChapterAggregate.Chapters {
		if chapter.ID == uuid.Nil {
			//This means that we are creating a new chapter.
			_, err := s.repo.GetCourseIDAndCreatedBy(ctx, allChapterAggregate.CourseId)
			if err != nil {
				return nil, errors.New("courseId error ")
			}
			exists, err := s.chapterRepo.IsChapterTitleExist(ctx, chapter.Title, allChapterAggregate.CourseId)
			if err != nil {
				return nil, errors.New("error while checking if this chapter already exist or not")
			}
			if exists {
				return nil, domain.ErrChapterExists
			}

			chapter.Chapters.ID = uuid.New()

			now := time.Now()
			chapter.Chapters.CreatedAt = now
			chapter.Chapters.UpdatedAt = now
			chapter.Chapters.CourseID = allChapterAggregate.CourseId

			_, err = s.chapterRepo.NewChapter(ctx, &chapter.Chapters)
			if err != nil {
				return nil, errors.New("error while inserting details of new chapter")
			}
			err = s.repo.UpdateCourseUpdatedAt(ctx, allChapterAggregate.CourseId)
			if err != nil {
				return nil, errors.New("error while updating updated_at")
			}
			//Now we are supposed to create lessons
			for _, lesson := range chapter.Lessons {
				_, err = s.AssistNewLessonInsertion(ctx, &lesson, chapter.Chapters.ID)
				if err != nil {
					return nil, err
				}
			}
			count, err := s.lessonRepo.GetLessonCountByChapterId(ctx, chapter.Chapters.ID)

			if err != nil {
				return nil, errors.New("error while fetching lesson count")

			}

			if count > 0 {
				err := s.lessonRepo.UpdateChapterStatusToPublish(ctx, chapter.Chapters.ID)

				if err != nil {
					return nil, errors.New("error while updating chapter status")
				}

			}

		} else {
			//This means we are updating an existing chapter.
			chapterToUpdate := &domain.Chapters{
				Title:       chapter.Chapters.Title,
				Description: chapter.Chapters.Description,
				ID:          chapter.Chapters.ID,
			}

			creatorID, err := s.chapterRepo.GetChapterOwnerbyID(ctx, chapter.Chapters.ID)
			if err != nil {
				return nil, err
			}

			// Check if the authenticated user is authorized
			if creatorID != userId {
				return nil, errors.New("unauthorized: you are not the owner of this chapter's course")
			}

			existingChapter, err := s.chapterRepo.GetChapterByID(ctx, chapter.ID)
			if err != nil {
				return nil, err
			}

			chapter.ID = existingChapter.ID

			_, err = s.chapterRepo.UpdateChapter(ctx, chapterToUpdate)
			if err != nil {
				return nil, err
			}

			for _, lesson := range chapter.Lessons {
				if lesson.Id == uuid.Nil {

					_, err = s.AssistNewLessonInsertion(ctx, &lesson, chapter.Chapters.ID)
					if err != nil {
						return nil, err
					}

				} else {
					//This means we are updating lesson
					_, err := s.AssistOldLessonUpdation(ctx, &lesson, chapter.Chapters.ID)
					if err != nil {
						return nil, err
					}
				}
				count, err := s.lessonRepo.GetLessonCountByChapterId(ctx, chapter.Chapters.ID)

				if err != nil {
					return nil, errors.New("error while fetching lesson count")

				}

				if count > 0 {
					err := s.lessonRepo.UpdateChapterStatusToPublish(ctx, chapter.Chapters.ID)

					if err != nil {
						return nil, errors.New("error while updating chapter status")
					}

				}
			}
		}
	}

	//delete questions
	if len(allChapterAggregate.DeletedQuestionIds) > 0 {
		err := s.lessonRepo.DeleteQuestionByIds(ctx, allChapterAggregate.DeletedQuestionIds)
		if err != nil {
			return nil, err
		}
	}

	//delete lessons
	for _, lessId := range allChapterAggregate.DeletedLessonsIds {
		less, err := s.lessonRepo.GetLessonsByID(ctx, lessId)

		if err != nil {
			if errors.Is(err, domain.ErrDataNotFound) {
				return nil, err
			}
			return nil, err
		}

		switch less.LessonType {
		case "pdf":

			lesson_pdf, err := s.lessonRepo.GetPdfByLessonId(ctx, less.ID)
			if err != nil {
				return nil, err
			}

			err = s.lessonRepo.DeletePdfByID(ctx, lesson_pdf.Id)
			if err != nil {
				return nil, err
			}

			err = s.lessonRepo.DeleteLessonByID(ctx, less.ID)
			if err != nil {
				return nil, err
			}

		case "video":

			lesson_video, err := s.lessonRepo.GetVideoByLessonId(ctx, less.ID)
			if err != nil {
				return nil, err
			}

			err = s.lessonRepo.DeleteVideoByID(ctx, lesson_video.Id)
			if err != nil {
				return nil, err
			}

			err = s.lessonRepo.DeleteLessonByID(ctx, less.ID)
			if err != nil {
				return nil, err
			}

		case "quiz":
			lesson_quiz, err := s.lessonRepo.GetQuizByLessonId(ctx, less.ID)
			if err != nil {
				return nil, err
			}

			err = s.lessonRepo.DeleteQuizById(ctx, lesson_quiz.Id)
			if err != nil {
				return nil, err
			}

			err = s.lessonRepo.DeleteLessonByID(ctx, less.ID)
			if err != nil {
				return nil, err
			}

		}
		count, err := s.lessonRepo.GetLessonCountByChapterId(ctx, less.ChapterID)

		if err != nil {
			return nil, err

		}

		if count > 0 {
			err := s.lessonRepo.UpdateChapterStatusToPublish(ctx, less.ChapterID)

			if err != nil {
				return nil, err
			}

		}
		if count == 0 {
			err := s.lessonRepo.UpdateChapterStatusToDraft(ctx, less.ChapterID)
			if err != nil {
				return nil, err
			}
		}
	}

	//delete chapters
	for _, chapId := range allChapterAggregate.DeletedChapterIds {
		chap, err := s.chapterRepo.GetChapterByID(ctx, chapId)
		if err != nil {

			return nil, err
		}

		err = s.chapterRepo.DeleteChapterByID(ctx, chap.ID)

		if err != nil {
			return nil, err
		}
	}
	err := s.repo.UpdateCourseUpdatedAt(ctx, allChapterAggregate.CourseId)
	if err != nil {
		return nil, errors.New("error while updating course updated_at")
	}

	return allChapterAggregate, nil
}

func (s *CourseService) UpdateCompleteCourse(ctx context.Context, c *domain.Courses, courseCategory string, allChapterAggregate *domain.UpdateCourseContentAggregate, price *domain.Price, userId uuid.UUID, courseID uuid.UUID, meta *domain.Meta) error {

	_, err := s.UpdateCourse(ctx, c, courseCategory, meta)
	if err != nil {
		return err
	}

	_, err = s.UpdateAllCourseChapters(ctx, allChapterAggregate, userId)
	if err != nil {
		return err
	}

	err = s.UpdateCoursePrice(ctx, price, meta)
	if err != nil {
		return err
	}

	return nil
}

func (s *CourseService) GetDetailCourse(ctx context.Context, userID, courseID uuid.UUID) (*domain.CourseDetails, error) {
	receivedCourse, err := s.repo.GetDetailCourse(ctx, userID, courseID)
	if err != nil {
		return nil, err
	}

	if receivedCourse.CoverImage != "" {
		presignedURL, err := s.AwsService.GetPreSignedURLRead(receivedCourse.CoverImage)
		if err != nil {
			return nil, err
		}
		receivedCourse.CoverImage = presignedURL
	}
	for chapterIdx, chapter := range receivedCourse.Chapters {
		for lessonIdx, lesson := range chapter.Lessons {
			if lesson.Pdf != nil && lesson.Pdf.PdfUrl != "" {
				pdfPresignedURL, err := s.AwsService.GetPreSignedURLRead(lesson.Pdf.PdfUrl)
				if err != nil {
					return nil, err
				}
				receivedCourse.Chapters[chapterIdx].Lessons[lessonIdx].Pdf.PdfUrl = pdfPresignedURL
			}
		}
	}

	return receivedCourse, nil
}

func (s *CourseService) UpdateCourseStatusByInstructor(ctx context.Context, cs *domain.CourseStatusByInstructor, meta *domain.Meta) error {

	courseDetail, err := s.repo.GetCourseByID(ctx, cs.CourseID)
	if err != nil {
		return err
	}
	fmt.Println("I am checking the statusses here")
	if courseDetail.Status != "published" {
		fmt.Println("The status is either draft or pending_review")
		if cs.Status != "draft" && cs.Status != "pending_review" {
			return errors.New("status not accepted")
		}
	}

	if cs.Status == "pending_review" {
		chaptercount, err := s.repo.GetChapterCount(ctx, cs.CourseID)
		if err != nil {
			return errors.New("error in getting the count")
		}
		if chaptercount == 0 {
			s.repo.UpdateCourseStatus(ctx, "draft", cs.CourseID)
			return errors.New("to review a course you must have atleast one published chapter ")
		}
	}

	go func(course *domain.Courses) {

		ctx := context.Background()

		notif := &domain.Notification{
			Title:      "Course Created",
			Subtitle:   fmt.Sprintf("Your course %s has been created and is pending approval", course.CourseTitle),
			Channel:    "in-app",
			EventType:  "course_created",
			Category:   "message",
			Status:     "unread",
			ReceiverID: course.CreatedBy,
		}
		notifAdmin := &domain.Notification{
			Title:     "Review New Course",
			Subtitle:  fmt.Sprintf("An instructor created a course %s. Verify the course before publishing.", course.CourseTitle),
			Channel:   "in-app",
			EventType: "course_created",
			Category:  "message",
			Status:    "unread",
			Receiver: domain.MapType{
				"role": "ROLE_ADMIN",
			},
		}
		if _, err := s.notificationService.CreateNotification(ctx, notifAdmin); err != nil {
			log.Println("notification error:", err)
		} else {
			log.Printf("notification for admin created for course %s\n", course.CourseTitle)
		}

		if _, err := s.notificationService.CreateNotification(ctx, notif); err != nil {
			log.Println("notification error:", err)
		} else {
			log.Printf("notification created for course %s\n", course.CourseTitle)
		}
	}(courseDetail)

	c, err := s.repo.GetCourseStatus(ctx, cs.CourseID)

	if err != nil {
		return err
	}

	uc, err := s.repo.UpdateCourseStatus(ctx, cs.Status, cs.CourseID)
	if err != nil {
		return err
	}

	beforeMap, err := StructToMap(c)
	if err != nil {
		return err
	}
	afterMap, err := StructToMap(uc)
	if err != nil {
		return err
	}

	diff := ComputeDiff(beforeMap, afterMap)

	audit := &domain.AuditLog{
		ActorId:    meta.UserID,
		ActorRole:  "Instructor",
		EntityType: "courses",
		EntityId:   c.CourseID,
		Action:     "course.status.update",
		OccurredAt: time.Now(),
		IpAddress:  meta.IPAddress,
		UserAgent:  meta.UserAgent,
		DiffJson:   diff,
	}

	err = s.auditService.CreateAudit(ctx, audit)
	if err != nil {
		return err
	}

	return nil

}
func (s *CourseService) UpdateCourseStatusByAdmin(ctx context.Context, c domain.CourseStatus, meta *domain.Meta) error {

	cs, err := s.repo.GetCourseStatus(ctx, c.CourseID)

	if err != nil {
		return err
	}

	if c.Status != "published" && c.Status != "rejected" {
		return errors.New("status not accepted")
	}

	if c.Status == "published" {
		chaptercount, err := s.repo.GetChapterCount(ctx, c.CourseID)
		if err != nil {
			return errors.New("error in getting the count")
		}
		if chaptercount == 0 {
			s.repo.UpdateCourseStatus(ctx, "draft", c.CourseID)
			return errors.New("to publish course you must have atleast one published chapter ")
		}
	}
	// courseDetail, err := s.repo.GetCourseByID(ctx, cs.CourseID)
	// if err != nil {
	// 	return err
	// }
	uc, err := s.repo.UpdateCourseStatusByAdmin(ctx, c)
	if err != nil {
		return err
	}

	go func(course *domain.CourseStatus) {
		var Title, Subtitle, EventType string
		ctx := context.Background()

		switch course.Status {
		case "published":
			Title = "Course Published"
			Subtitle = fmt.Sprintf("Your course %s is approved by the admin and is published", course.CourseTitle)
			EventType = "course_approved"
		case "rejected":
			Title = "Course Rejected"
			Subtitle = fmt.Sprintf("Your course %s is rejected by the admin due to the following remarks %s", course.CourseTitle, course.AdminRemarks)
			EventType = "course_rejected"
		}

		if EventType == "" {
			log.Printf("no notification created for course %s — unsupported status %s", course.CourseTitle, course.Status)
			return
		}

		notif := &domain.Notification{
			Title:      Title,
			Subtitle:   Subtitle,
			Channel:    "in-app",
			EventType:  EventType,
			Category:   "message",
			Status:     "unread",
			ReceiverID: course.CreatedBy,
		}

		if _, err := s.notificationService.CreateNotification(ctx, notif); err != nil {
			log.Println("notification error:", err)
		} else {
			log.Printf("notification created for course %s\n", course.CourseTitle)
		}
	}(uc)

	beforeMap, err := StructToMap(cs)
	if err != nil {
		return err
	}
	afterMap, err := StructToMap(uc)
	if err != nil {
		return err
	}

	diff := ComputeDiff(beforeMap, afterMap)
	if diff != nil {
		audit := &domain.AuditLog{
			ActorId:    meta.UserID,
			ActorRole:  "Admin",
			EntityType: "courses",
			EntityId:   cs.CourseID,
			Action:     "course.status.update",
			OccurredAt: time.Now(),
			IpAddress:  meta.IPAddress,
			UserAgent:  meta.UserAgent,
			DiffJson:   diff,
		}
		err = s.auditService.CreateAudit(ctx, audit)
		if err != nil {
			return err
		}

	}
	return nil
}

func (s *CourseService) UpdateCoursePrice(ctx context.Context, price *domain.Price, meta *domain.Meta) error {

	course, err := s.repo.GetCourseByID(ctx, price.CourseID)
	if err != nil {
		return nil
	}

	updatedPrice, err := s.repo.UpdateCoursePrice(ctx, price)
	if err != nil {
		return err
	}

	beforeMap, err := StructToMap(course)
	if err != nil {
		return err
	}
	afterMap, err := StructToMap(updatedPrice)
	if err != nil {
		return err
	}

	diff := ComputeDiff(beforeMap, afterMap)
	if diff != nil { // only log if something actually changed
		audit := &domain.AuditLog{
			ActorId:    price.UserId,
			ActorRole:  "Instructor",
			EntityType: "courses",
			EntityId:   price.CourseID,
			Action:     "course.update.price",
			OccurredAt: time.Now(),
			IpAddress:  meta.IPAddress,
			UserAgent:  meta.UserAgent,
			DiffJson:   diff,
		}
		err = s.auditService.CreateAudit(ctx, audit)
		if err != nil {
			return err
		}
	}
	return nil

}
func (s *CourseService) UpdateCourseDuration(ctx context.Context, duration string, courseID uuid.UUID) error {
	return s.repo.UpdateCourseDuration(ctx, duration, courseID)
}
func (s *CourseService) DeleteCourse(ctx context.Context, courseId uuid.UUID, meta *domain.Meta) error {

	course, err := s.repo.GetCourseByID(ctx, courseId)
	if err != nil {

		return err
	}

	err = s.repo.DeleteCourseByID(ctx, course.ID)
	if err != nil {
		return err
	}
	beforeMap, err := StructToMap(course)
	if err != nil {
		return err
	}

	audit := &domain.AuditLog{
		ActorId:    meta.UserID,
		ActorRole:  "Instructor",
		EntityType: "courses",
		EntityId:   course.ID,
		Action:     "course.delete",
		OccurredAt: time.Now(),
		IpAddress:  meta.IPAddress,
		UserAgent:  meta.UserAgent,
		DiffJson: map[string]any{
			"before": beforeMap,
			"after":  nil,
		},
	}
	err = s.auditService.CreateAudit(ctx, audit)
	if err != nil {
		return err
	}

	return nil
}

func (s *CourseService) GetCategoryName(ctx context.Context) ([]domain.CategoryList, error) {
	return s.repo.GetCategoryName(ctx)
}
func (s *CourseService) GetInstructorNameOfPublishedCourse(ctx context.Context) ([]*domain.InstructorList, error) {
	return s.repo.GetInstructorNameOfPublishedCourse(ctx)

}
func (s *CourseService) GetAllCourse(ctx context.Context, categoryParam, userParam string, page, size uint64, searchstring string) ([]*domain.CourseList, int, error) {
	var categoryIDs []string
	var userIDs []string

	if categoryParam != "" {
		categoryIDs = strings.Split(categoryParam, ",")
	}
	if userParam != "" {
		userIDs = strings.Split(userParam, ",")
	}
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 9
	}

	receivedCourses, count, err := s.repo.GetAllCourse(ctx, categoryIDs, userIDs, page, size, searchstring)
	if err != nil {
		return nil, 0, err
	}

	for _, course := range receivedCourses {
		if course.CoverImage != "" {
			presignedURL, err := s.AwsService.GetPreSignedURLRead(course.CoverImage)
			if err != nil {
				return nil, 0, err
			}
			course.CoverImage = presignedURL
		}

	}

	return receivedCourses, count, nil

}
func (s *CourseService) GetAllCourseCursor(ctx context.Context, categoryParam, userParam, searchTerm, cursor string, limit uint64) (*domain.PaginatedCoursesResponse, error) {

	var categoryIDs []string
	var userIDs []string

	if categoryParam != "" {
		categoryIDs = strings.Split(categoryParam, ",")
	}
	if userParam != "" {
		userIDs = strings.Split(userParam, ",")
	}

	var cursorCreatedAt string
	var cursorID string
	if cursor != "" {
		decoded, err := base64.StdEncoding.DecodeString(cursor)
		if err != nil {
			return nil, fmt.Errorf("invalid cursor format: %w", err)
		}
		var cursorData domain.CursorPagination
		if err := json.Unmarshal(decoded, &cursorData); err != nil {
			return nil, fmt.Errorf("invalid cursor data: %w", err)
		}
		cursorCreatedAt = cursorData.CreatedAt.Format(time.RFC3339Nano)
		cursorID = cursorData.ID.String()
	}

	fetchLimit := limit + 1
	courses, err := s.repo.GetAllCourseCursor(ctx, categoryIDs, userIDs, fetchLimit, searchTerm, cursorCreatedAt, cursorID)
	if err != nil {
		return nil, err
	}

	hasMore := len(courses) > int(limit)
	if hasMore {

		courses = courses[:limit]
	}

	for i := range courses {
		if courses[i].CoverImage != "" {
			presignedURL, err := s.AwsService.GetPreSignedURLRead(courses[i].CoverImage)
			if err != nil {
				return nil, err
			}
			courses[i].CoverImage = presignedURL
		}
	}

	resp := &domain.PaginatedCoursesResponse{
		Courses: courses,
		HasMore: hasMore,
	}

	if len(courses) > 0 {
		last := courses[len(courses)-1]

		if hasMore {
			nextCursorData, err := json.Marshal(map[string]any{
				"created_at": last.CreatedAt,
				"id":         last.ID,
			})
			if err != nil {
				return nil, fmt.Errorf("failed to marshal next cursor: %w", err)
			}
			nextCursor := base64.StdEncoding.EncodeToString(nextCursorData)
			resp.NextURL = nextCursor
		}

		if cursor != "" {
			first := courses[0]
			prevCursorData, err := json.Marshal(map[string]any{
				"created_at": first.CreatedAt,
				"id":         first.ID,
			})
			if err != nil {
				return nil, fmt.Errorf("failed to marshal prev cursor: %w", err)
			}
			prevCursor := base64.StdEncoding.EncodeToString(prevCursorData)
			resp.PreviousURL = prevCursor
		}
	}

	return resp, nil
}
func (s *CourseService) GetCourseDetailsForStudent(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForStudent, error) {

	receivedCourse, err := s.repo.GetCourseDetailsForStudent(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if receivedCourse.Profile.ProfilePic != "" {
		presignedURL, err := s.AwsService.GetPreSignedURLRead(receivedCourse.Profile.ProfilePic)
		if err != nil {
			return nil, err
		}
		receivedCourse.Profile.ProfilePic = presignedURL
	}

	if receivedCourse.CoverImage != "" {
		presignedURL, err := s.AwsService.GetPreSignedURLRead(receivedCourse.CoverImage)
		if err != nil {
			return nil, err
		}
		receivedCourse.CoverImage = presignedURL
	}
	for chapterIdx, chapter := range receivedCourse.Chapters {
		for lessonIdx, lesson := range chapter.Lessons {
			if lesson.Pdf != nil && lesson.Pdf.PdfUrl != "" {
				pdfPresignedURL, err := s.AwsService.GetPreSignedURLRead(lesson.Pdf.PdfUrl)
				if err != nil {
					return nil, err
				}
				receivedCourse.Chapters[chapterIdx].Lessons[lessonIdx].Pdf.PdfUrl = pdfPresignedURL
			}
		}
	}
	return receivedCourse, err

}
func (s *CourseService) GetCourseDetailsForAdmin(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForAdmin, error) {

	receivedCourse, err := s.repo.GetCourseDetailsForAdmin(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if receivedCourse.CoverImage != "" {
		presignedURL, err := s.AwsService.GetPreSignedURLRead(receivedCourse.CoverImage)
		if err != nil {
			return nil, err
		}
		receivedCourse.CoverImage = presignedURL
	}
	for chapterIdx, chapter := range receivedCourse.Chapters {
		for lessonIdx, lesson := range chapter.Lessons {
			if lesson.Pdf != nil && lesson.Pdf.PdfUrl != "" {
				pdfPresignedURL, err := s.AwsService.GetPreSignedURLRead(lesson.Pdf.PdfUrl)
				if err != nil {
					return nil, err
				}
				receivedCourse.Chapters[chapterIdx].Lessons[lessonIdx].Pdf.PdfUrl = pdfPresignedURL
			}
		}
	}
	return receivedCourse, err
}

func (s *CourseService) GetCourseDetailsForEnrolledStudent(ctx context.Context, courseID, userID uuid.UUID) (*domain.CourseDetailsForStudent, error) {

	err := s.enrollmentService.IsStudentEnrolled(ctx, userID, courseID)
	if err != nil {
		return nil, err
	}

	receivedCourse, err := s.repo.GetCourseDetailsForEnrolledStudent(ctx, userID, courseID)
	if err != nil {
		return nil, err
	}
	if receivedCourse.CoverImage != "" {
		presignedURL, err := s.AwsService.GetPreSignedURLRead(receivedCourse.CoverImage)
		if err != nil {
			return nil, err
		}
		receivedCourse.CoverImage = presignedURL
	}
	for chapterIdx, chapter := range receivedCourse.Chapters {
		for lessonIdx, lesson := range chapter.Lessons {
			if lesson.Pdf != nil && lesson.Pdf.PdfUrl != "" {
				pdfPresignedURL, err := s.AwsService.GetPreSignedURLRead(lesson.Pdf.PdfUrl)
				if err != nil {
					return nil, err
				}
				receivedCourse.Chapters[chapterIdx].Lessons[lessonIdx].Pdf.PdfUrl = pdfPresignedURL
			}
		}
	}
	return receivedCourse, err
}

func (s *CourseService) GetOneCourse(ctx context.Context, courseID uuid.UUID) (*domain.CourseList, error) {

	receivedCourse, err := s.repo.GetOneCourse(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if receivedCourse.CoverImage != "" {
		presignedURL, err := s.AwsService.GetPreSignedURLRead(receivedCourse.CoverImage)
		if err != nil {
			return nil, err
		}
		receivedCourse.CoverImage = presignedURL
	}
	return receivedCourse, err
}

func (s *CourseService) GetInstructorDetailByCourseID(ctx context.Context, courseID uuid.UUID) (*domain.Profile, error) {
	return s.repo.GetInstructorDetailByCourseID(ctx, courseID)
}
func (s *CourseService) GetCourseByID(ctx context.Context, courseID uuid.UUID) (*domain.Courses, error) {
	return s.repo.GetCourseByID(ctx, courseID)
}

func (s *CourseService) GetCourseWithInstructorByID(ctx context.Context, courseID uuid.UUID) (*domain.CourseWithInstructor, error) {
	return s.repo.GetCourseWithInstructorByID(ctx, courseID)
}

func (s *CourseService) CalculateCourseDuration(ctx context.Context, courseID uuid.UUID) (string, error) {
	totalDurations, err := s.repo.GetLessondurationsFromCourseID(ctx, courseID)
	if err != nil {
		return "", err
	}
	var total time.Duration
	for _, d := range totalDurations {
		duration, err := time.ParseDuration(*d)
		if err != nil {
			fmt.Printf("Invalid duration: %s\n", *d)
			continue
		}
		total += duration
	}
	hours := int(total.Hours())
	minutes := int(total.Minutes()) % 60
	seconds := int(total.Seconds()) % 60

	totalTimeinStringtring := fmt.Sprintf("%dh%dm%ds", hours, minutes, seconds)

	return totalTimeinStringtring, nil
}
func (s *CourseService) UpdateCourseRating(ctx context.Context) error {

	courseRating, err := s.RatingService.GetCourseRating(ctx)

	if err != nil {

		return err
	}
	for _, courses := range courseRating {

		err = s.repo.UpdateCourseRating(ctx, courses)
		if err != nil {

			return err
		}

	}

	return nil

}
func (s *CourseService) UpdateEnrolledStudents(ctx context.Context, courseID uuid.UUID) error {
	return s.repo.UpdateEnrolledStudents(ctx, courseID)
}

func (s *CourseService) GetLanguagesAndCategories(ctx context.Context) ([]*domain.Language, []*domain.CourseCategory, error) {
	langs, err := s.repo.GetLanguages(ctx)
	if err != nil {
		return nil, nil, err
	}

	cats, err := s.repo.GetCourseCategories(ctx)
	if err != nil {
		return nil, nil, err
	}

	return langs, cats, nil
}
func (s *CourseService) GetCourseCategories(ctx context.Context) ([]*domain.CourseCategory, error) {

	cats, err := s.repo.GetCourseCategories(ctx)
	if err != nil {
		return nil, err
	}
	return cats, nil

}

func (s *CourseService) GetAllCourseByInstructorID(ctx context.Context, instructorID uuid.UUID, size, page uint64) ([]*domain.CourseList, error) {

	courses, err := s.repo.GetAllCourseByInstructorID(ctx, instructorID, size, page)
	if err != nil {
		return nil, err
	}
	for _, course := range courses {
		course.Revenue = float64(course.Price * float64(course.EnrolledStudentCount))
	}

	for i := range courses {
		if courses[i].CoverImage != "" {
			presignedURL, err := s.AwsService.GetPreSignedURLRead(courses[i].CoverImage)
			if err != nil {
				return nil, err
			}
			courses[i].CoverImage = presignedURL
		}
	}
	return courses, err

}
func (s *CourseService) GetCourseReviews(ctx context.Context, courseID uuid.UUID) ([]*domain.Review, error) {

	return s.repo.GetCourseReviews(ctx, courseID)

}
func (s *CourseService) GetInstructorStats(ctx context.Context, userID uuid.UUID) (*domain.Instructor, error) {
	return s.repo.GetInstructorStats(ctx, userID)

}

func (s *CourseService) GetReviewAndInstructorStats(ctx context.Context, courseID uuid.UUID) (*domain.ReviewAndStats, error) {

	count, err := s.repo.CountCourseRatingSubmissions(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get instructor ID: %w", err)
	}
	instructorStats, err := s.repo.GetInstructorStats(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get instructor ID: %w", err)
	}
	reviews, err := s.repo.GetCourseReviews(ctx, courseID)
	for i := range reviews {
		if reviews[i].ProfilePic != "" {
			presignedURL, err := s.AwsService.GetPreSignedURLRead(reviews[i].ProfilePic)
			if err != nil {
				return nil, err
			}
			reviews[i].ProfilePic = presignedURL
		}
		if err != nil {
			return nil, fmt.Errorf("failed to get course reviews: %w", err)
		}
	}
	return &domain.ReviewAndStats{
		ReviewCount: count,
		Reviews:     reviews,
		Instructor:  instructorStats,
	}, nil

}
func (s *CourseService) GetCourseListForAdmin(ctx context.Context) ([]*domain.CourseListForAdmin, error) {
	return s.repo.GetCourseListForAdmin(ctx)
}
func (s *CourseService) UpdateCourseUpdatedAt(ctx context.Context, courseID uuid.UUID) error {
	return s.repo.UpdateCourseUpdatedAt(ctx, courseID)
}
func (s *CourseService) GetCourseListForAdminPagination(ctx context.Context, searchTerm string, page, size uint64) ([]*domain.CourseListForAdmin, int, error) {
	return s.repo.GetCourseListForAdminPagination(ctx, searchTerm, page, size)
}
func (s *CourseService) GetCourseIDAndCreatedBy(ctx context.Context, courseId uuid.UUID) (*domain.CourseCreatedAndId, error) {
	return s.repo.GetCourseIDAndCreatedBy(ctx, courseId)
}

func (s *CourseService) GetInstructorCourseStats(ctx context.Context, instructorID uuid.UUID) (*domain.CourseStats, error) {

	total, err := s.repo.GetTotalEnrollments(ctx, instructorID)
	if err != nil {
		return nil, err
	}

	notStarted, err := s.repo.GetNotStartedCount(ctx, instructorID)
	if err != nil {
		return nil, err
	}

	inProgress, err := s.repo.GetInProgressCount(ctx, instructorID)
	if err != nil {
		return nil, err
	}

	completed, err := s.repo.GetCompletedCount(ctx, instructorID)
	if err != nil {
		return nil, err
	}
	activeStudent, err := s.repo.GetActiveStudentCount(ctx, instructorID)
	if err != nil {
		return nil, err
	}
	return &domain.CourseStats{
		TotalEnrollments:   total,
		NotStartedCount:    notStarted,
		InProgressCount:    inProgress,
		CompletedCount:     completed,
		ActiveStudentCount: activeStudent,
	}, nil
}
func (s *CourseService) GetCourseProgressStatsForStudent(ctx context.Context, studentID uuid.UUID) (*domain.CourseProgressStatsForStudent, error) {
	return s.repo.GetCourseProgressStatsForStudent(ctx, studentID)
}
