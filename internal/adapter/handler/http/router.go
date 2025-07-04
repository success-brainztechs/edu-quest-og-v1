package http

import (
	"github.com/brainztechs/edu-quest/internal/adapter/config"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
)

// Router is a wrapper for HTTP router
type Router struct {
	*gin.Engine
}

func NewRouter(
	config *config.HTTP,
	token port.TokenService,
	userHandler UserHandler,
	roleHandler RoleHandler,
	authHandler AuthHandler,
	courseHandler CourseHandler,
	chapterHandler ChapterHandler,
	lessonHandler LessonHandler,
	enrollmentHandler EnrollmentHandler,
	progressHandler ProgressTrackingHandler,
	quizHandler QuizHandler,
	notesHandler NotesHandler,
) (*Router, error) {

	router := gin.Default()
	allowedOrigins := config.AllowedOrigins
	router.Use(CORSMiddleware(allowedOrigins))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	api := router.Group("/api")

	v3 := api.Group("/student").Use(authMiddleware(token))
	{
		v3.POST("/check-for-enrollment", enrollmentHandler.CheckStudentForEnrollment)
		v3.POST("/enroll", enrollmentHandler.Enroll)
		v3.GET("/enrolledstudent/courses-detail/:course_id", courseHandler.GetCourseDetailsForEnrolledStudent)
		v3.GET("/GetAllEnrolledCourseList", enrollmentHandler.GetAllCourseListofEnrolledStudent)
		v3.GET("/GetCountOfEnrolledCourse", enrollmentHandler.GetCourseCountOfEnrolledStudent)
		v3.POST("/Course/lesson/complete", progressHandler.MarkLessonAsComplete)
		v3.GET("enrolledstudent/Course/:course_id", progressHandler.GetCourseProgressPercent)
		v3.PUT("enrolledstudent/Course/:course_id", progressHandler.UpdateLastAccessedTimeStamp)
		v3.GET("enrolledstudent/Course/Lesson/:lesson_id", notesHandler.GetNotes)
		v3.POST("enrolledstudent/Course/Lesson/:lesson_id", notesHandler.CreateNotes)
		v3.PUT("enrolledstudent/Course/Lesson/:lesson_id", notesHandler.UpdateNotes)
	}

	v2 := api.Group("/public")
	{
		v2.GET("/courses/single-course/:course_id", courseHandler.GetSingleDetailOfCourse)

		v2.GET("/courses", courseHandler.GetAllCourse)
		v2.GET("/courses-detail/:course_id", courseHandler.GetCourseDetailsForStudent)

		courses := v2.Group("/courses")
		{
			filterParam := courses.Group("/filter-param")
			{
				filterParam.GET("/categories", courseHandler.GetAllCategory)
				filterParam.GET("/instructor", courseHandler.GetInstructorNames)
			}
		}
	}

	v1 := api.Group("/auth")
	{
		v1.POST("/login", authHandler.Login)
		v1.POST("/register", userHandler.RegisterUser)
	}

	authUser := api.Group("/users").Use(authMiddleware(token))
	{
		authUser.POST("/role", roleHandler.CreateRole)
		authUser.GET("/me", userHandler.GetProfile)
		authUser.PUT("/updatepassword", userHandler.UpdatePassword)
		authUser.PUT("/update", userHandler.UpdateProfile)
	}

	authCourse := api.Group("/courses").Use(authMiddleware(token), instructorMiddleware())
	{
		authCourse.GET("", courseHandler.GetCourse)
		authCourse.GET("/course-category", courseHandler.GetAllCategory)
		authCourse.GET(":id", courseHandler.GetCourseDetails)
		authCourse.DELETE(":id", courseHandler.DeleteCourse)
		authCourse.PUT(":id/status-price", courseHandler.UpdateCourseStatusAndPrice)
		authCourse.PUT(":id", courseHandler.UpdateCourse)
		authCourse.POST("", courseHandler.CreateCourse)
		authCourse.POST("/:id/chapters", chapterHandler.CreateChapter)
		authCourse.PUT("/:id/chapters/:chapter_id", chapterHandler.UpdateChapter)
		authCourse.PUT("/:id/chapters/reorder", chapterHandler.ReorderChapter)
		authCourse.DELETE("/:id/chapters/:chapter_id", chapterHandler.DeleteChapter)
		authCourse.POST("/:id/chapters/:chapter_id/lessons", lessonHandler.CreateLesson)
		authCourse.PUT("/:id/chapters/:chapter_id/lessons/:lesson_id", lessonHandler.UpdateLesson)
		authCourse.PUT("/:id/chapters/:chapter_id/lessons/:lesson_id/preview", lessonHandler.UpdateLessonPreview)
		authCourse.PUT("/:id/chapters/:chapter_id/lessons/reorder", lessonHandler.ReorderLesson)
		authCourse.DELETE("/:id/chapters/:chapter_id/lessons/:lesson_id", lessonHandler.DeleteLesson)
	}

	authQuiz := api.Group("/quizzes").Use(authMiddleware(token))
	{
		authQuiz.POST(":id/questions", quizHandler.CreateQuestion)
		authQuiz.PUT(":id/questions/:ques_id", quizHandler.UpdateQuestion)
		authQuiz.DELETE(":id/questions/:ques_id", quizHandler.DeleteQuestionById)
		authQuiz.POST(":id/play-quiz", quizHandler.InsertQuizAnswers)
		authQuiz.GET("questions/:lesson_id", quizHandler.GetQuzDetailsFromLessonID)
	}

	return &Router{
		router,
	}, nil

}
