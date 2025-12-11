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
	ratingHandler RatingHandler,
	seedHandler SeedHandler,
	sessionHandler SessionHandler,
	muxHandler MuxHandler,
	AwsHandler AwsHandler,
	profileProgressHandler ProfileProgressTrackingHandler,
	paymentHandler PaymentHandler,
	helpSupportHandler HelpSupportHandler,
	khaltiHandler KhaltiPaymentHandler,
	esewaHandler EsewaPaymentHandler,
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

	auth := api.Group("/auth")

	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/register", userHandler.RegisterUser)
		auth.POST("/verify-profile", userHandler.VerifyProfile)
		auth.POST("/refresh-token", authHandler.Refresh)

	}
	protected := api.Group("/aws").Use(authMiddleware(token))

	{

		protected.POST("/upload-url", AwsHandler.CreatePresignedUrl)

	}

	public := api.Group("/public")
	{
		public.POST("/create-help", helpSupportHandler.CreateSupportRequest)

		public.POST("/videos/upload-url", muxHandler.CreateUPloadUrl)

		public.POST("webhooks/mux", muxHandler.Webhook)

		public.GET("/courses/single-course/:course_id", courseHandler.GetSingleDetailOfCourse)
		public.GET("/list/countries", seedHandler.GetCountries)

		public.GET("platform-rates", paymentHandler.GetConstants)

		public.GET("/courses", courseHandler.GetAllCourse)
		public.GET("/courses-detail/:course_id", courseHandler.GetCourseDetailsForStudent)
		public.GET("/reviews/:course_id", courseHandler.GetReviewAndInstructorStats)
		public.GET("/session-booking", sessionHandler.GetInstructorProfile)
		public.GET("/session-booking-cursor", sessionHandler.GetInstructorProfileCursor)

		courses := public.Group("/courses")
		{
			public.GET("/courses-cursor", courseHandler.GetAllCourseCursor)
			filterParam := courses.Group("/filter-param")
			{
				filterParam.GET("/categories", courseHandler.GetAllCategory)
				filterParam.GET("/instructor", courseHandler.GetInstructorNames)
			}
		}
	}
	admin := api.Group("/admin").Use(authMiddleware(token), AdminMiddleware())
	{
		admin.GET("/list/session-bookings", sessionHandler.GetAllSessionBookingList)
		admin.GET("/booking-stats", sessionHandler.GetBookingsSummary)
		admin.POST("/list/session-bookings/:booking_id", sessionHandler.UpdateBookingList)
		admin.GET("list/users", userHandler.GetAllUsers)
		admin.GET("list/users/:id", userHandler.GetAllUsersFromID)
		admin.GET("admin-stats", userHandler.GetUserStatsForAdmin)
		admin.GET("/list/instructors", userHandler.GetInstructorsListForAdmin)
		admin.GET("/list/instructors/:id", userHandler.GetInstructorDetailsForAdmin)
		admin.PUT("/list/instructors/:id", userHandler.VerifyInstructor)
		admin.POST("instructors/verify-email", userHandler.RequestToVerifyEmail)
		admin.POST("instructors/verify-phone", userHandler.RequestToVerifyPhoneNumber)
		admin.PUT("/courses/:id/status", courseHandler.UpdateCourseStatusByAdmin)
		admin.GET("/list/courses", courseHandler.GetCourseListForAdminPagination)
		admin.GET("/course-detail/:course_id", courseHandler.GetCourseDetailsForAdmin)
		admin.GET("/notification", userHandler.GetNotificationsForAdmin)
		admin.GET("/list/instructor-billing", userHandler.ListOfWithdrawalsRequest)
		admin.GET("/list/instructor-billing/:id", userHandler.WithdrawalsRequestFromID)
		admin.POST("/settle-payment/:withdraw_request_id", paymentHandler.SettleInstructorWithdrawalRequest)
		admin.GET("/pending-count", userHandler.GetCountsForAdmin)
		admin.PUT("/approve-payment-request/:id", paymentHandler.ApproveWithdrawalRequest)
		admin.PUT("/update-system-constants", paymentHandler.UpdateConstant)
		admin.POST("/update-system-constants", paymentHandler.CreateConstants)
		admin.GET("/admin-stats-for-billing", paymentHandler.GetAdminDashboardRevenue)
		admin.GET("/get-list-help-requests", helpSupportHandler.ListHelpRequests)
		admin.GET("/get-help-requests/:id", helpSupportHandler.GetHelpRequestByID)
		admin.PUT("/update-help-requests/:id", helpSupportHandler.UpdateHelpRequest)

	}
	student := api.Group("/student").Use(authMiddleware(token))

	{
		student.POST("/session-booking", sessionHandler.CreateSessionBooking)
		student.GET("/session-booking/:profile_id", sessionHandler.GetInstructorProfileDetails)
		student.POST("/check-for-enrollment", enrollmentHandler.CheckStudentForEnrollment)
		student.POST("/enroll", enrollmentHandler.Enroll)
		student.GET("/enrolledstudent/courses-detail/:course_id", courseHandler.GetCourseDetailsForEnrolledStudent)
		student.GET("/GetAllEnrolledCourseList", enrollmentHandler.GetAllCourseListofEnrolledStudent)
		student.GET("/GetCountOfEnrolledCourse", enrollmentHandler.GetCourseCountOfEnrolledStudent)
		student.POST("/Course/lesson/complete", progressHandler.MarkLessonAsComplete)
		student.GET("/profile/stats", progressHandler.GetCourseStats)
		student.GET("enrolledstudent/Course/:course_id", progressHandler.GetCourseProgressPercent)
		student.PUT("enrolledstudent/Course/:course_id", progressHandler.UpdateLastAccessedTimeStamp)
		student.GET("enrolledstudent/Course/Lesson/:lesson_id", notesHandler.GetNotes)
		student.POST("enrolledstudent/Course/Lesson/:lesson_id", notesHandler.CreateNotes)
		student.PUT("enrolledstudent/Course/Lesson/:lesson_id", notesHandler.UpdateNotes)
		student.GET("/list/session-bookings", sessionHandler.GetStudentBookings)
		student.GET("/dashboard", userHandler.GetStudentDashBoardValue)
		student.POST("/checkout-session", paymentHandler.InitiateCheckoutSession)
		student.POST("/initiate-payment", paymentHandler.InitiatePayment)

		//API khalti/initiate is obselete
		student.POST("khalti/initiate", khaltiHandler.InitiatePayment)
		student.GET("khalti/lookup", khaltiHandler.LookupPayment)

		//API /esewa/initiate is obselete
		student.POST("/esewa/initiate", esewaHandler.InitiatePayment)

	}

	instructor := api.Group("/instructor").Use(authMiddleware(token), instructorMiddleware())
	{
		instructor.GET("/languages-categories", courseHandler.GetLanguagesAndCategories)
		instructor.GET("/categories", courseHandler.GetCourseCategories)
		instructor.POST("/bio", userHandler.InsertInstructorBio)
		instructor.POST("/certifications", userHandler.InsertInstructorCertifications)
		instructor.POST("/track-progress", profileProgressHandler.TrackProfileProgressStep)
		instructor.POST("/educations", userHandler.InsertInstructorEducations)
		instructor.POST("/video-intro", userHandler.InsertInstructorVideoUrl)
		instructor.POST("/availability", userHandler.InsertInstructorAvailability)
		instructor.PUT("/availability", userHandler.UpdateInstructorAvailability)
		instructor.DELETE("/availability/:id", userHandler.DeleteInstructorAvailability)
		instructor.GET("/availability", userHandler.GetInstructorAvailability)
		instructor.POST("/pricing", userHandler.InsertInstructorPricing)
		instructor.GET("/pricing", userHandler.GetInstructorPricing)
		instructor.GET("/courses", courseHandler.GetAllCoursebyInstrucorID)
		instructor.GET("/get-profile-details", userHandler.GetCompleteInstructorProfile)
		instructor.PUT("/update-basic-info", userHandler.UpdateBasicInstructorInfo)
		instructor.PUT("/update-about-skills", userHandler.UpdateInstructorAboutsAndSkills)
		instructor.PUT("/update-certifications", userHandler.UpdateInstructorCertificates)
		instructor.PUT("/update-educations", userHandler.UpdateInstructorEducations)
		instructor.PUT("/save-complete-profile", userHandler.UpdateCompleteInstructorProfile)
		instructor.GET("/get-profile-progress", userHandler.GetInstructorProfileProgress)
		instructor.GET("/list/session-bookings", sessionHandler.GetTutorBookings)
		instructor.POST("/list/seesion-bookings/meet-link/:booking_id", sessionHandler.AddMeetLink)
		instructor.POST("/list/session-bookings/:booking_id", sessionHandler.MarkSessionComplete)
		instructor.GET("/tutor-stats", sessionHandler.GetTutorStats)
		instructor.GET("/list/students", userHandler.GetStudentListForInstructor)
		instructor.GET("/list/student-by-course", userHandler.GetStudentsGroupedInCourses)
		instructor.POST("/create/bank-record", paymentHandler.CreateBankRecord)
		instructor.PUT("/update/bank-record/:id", paymentHandler.UpdateBankRecord)
		instructor.GET("/withdrawals/calculate", paymentHandler.CalculateWithdrawal)
		instructor.POST("/withdrawals", paymentHandler.RequestWithdrawal)
		instructor.GET("/list/instructor-billing", paymentHandler.ListOfWithdrawalsRequestForInstructor)
		instructor.GET("/instructor-billing/:id", paymentHandler.GetWithdrawalRequestByIdForInstructor)
		instructor.PUT("/instructor-billing/:id", paymentHandler.CancelWithdrawRequest)
		instructor.GET("/bank-account-exists", paymentHandler.CheckIfBankExistsOfInstructor)
		instructor.GET("/instructor-stats-for-billing", paymentHandler.GetInstructorRevenue)
		instructor.GET("/instructor-stats-for-student", courseHandler.GetInstructorStats)
		instructor.GET("/instructor-stats-for-session", sessionHandler.GetSessionStats)
		instructor.GET("/bank-details", paymentHandler.GetBankAccountByInstructor)

	}
	rating := api.Group("/review-rating")
	{
		rating.POST("", ratingHandler.RateCourseAndInstructor)
		rating.POST("/session", ratingHandler.RateSessionAndInstructor)

		rating.GET("/course-info", ratingHandler.GetCoursInfoFromRatingToken)
		rating.GET("/session-info", ratingHandler.GetSessionInfoFromRatingToken)

	}

	user := api.Group("/users").Use(authMiddleware(token))
	{
		user.GET("/create-otp", userHandler.SendOTPForPhoneVerification)
		user.POST("/session-booking/create-otp", userHandler.SendOTPPhoneForSessionBooking)
		user.GET("/notification", userHandler.GetNotifications)
		user.PUT("/notification/mark-as-read/:id", userHandler.MarkAsRead)
		user.DELETE("/notification/:id", userHandler.DeleteNotification)
		user.PUT("/notification/mark-all-as-read", userHandler.MarkAllAsRead)
		user.POST("/verify-phone", userHandler.VerifyPhone)
		user.POST("/verify-phone-session-booking", userHandler.VerifyPhoneByOtpForSessionBooking)
		user.POST("/request-verify-email", userHandler.RequestVerifyEmail)
		user.POST("/role", roleHandler.CreateRole)
		user.GET("/me", userHandler.GetProfile)
		user.GET("/instructor-stats", userHandler.GetInstructorStats)
		user.PUT("/updatepassword", userHandler.UpdatePassword)
		user.POST("/delete-user", userHandler.DeleteUser)
		user.PUT("/update", userHandler.UpdateProfile)
		user.POST("/logout", authHandler.Logout)

	}

	course := api.Group("/courses").Use(authMiddleware(token), instructorMiddleware())
	{

		course.GET("", courseHandler.GetCourse)
		course.GET("/course-category", courseHandler.GetAllCategory)
		course.GET(":id", courseHandler.GetCourseDetails)
		course.DELETE(":id", courseHandler.DeleteCourse)
		course.PUT(":id/status-price-duration", courseHandler.UpdateCourseStatusDurationPrice)
		course.PUT(":id", courseHandler.UpdateCourse)
		course.PUT(":id/update-chapters", courseHandler.UpdateAllCourseChapters)
		course.PUT(":id/update-pricing", courseHandler.UpdateCoursePricingAndPrice)
		course.PUT(":id/update-status", courseHandler.UpdateCourseStatus)
		course.PUT(":id/update-complete-course", courseHandler.UpdateCompleteCourse)
		course.POST("", courseHandler.CreateCourse)
		course.POST("/:id/chapters", chapterHandler.CreateChapter)
		course.PUT("/:id/chapters/:chapter_id", chapterHandler.UpdateChapter)
		course.PUT("/:id/chapters/reorder", chapterHandler.ReorderChapter)
		course.DELETE("/:id/chapters/:chapter_id", chapterHandler.DeleteChapter)
		course.POST("/:id/chapters/:chapter_id/lessons", lessonHandler.CreateLesson)
		course.POST("/:id/chapters/:chapter_id/quiz", quizHandler.CreateQuiz)
		course.PUT("/:id/chapters/:chapter_id/lessons/:lesson_id", lessonHandler.UpdateLesson)
		course.PUT("/:id/chapters/:chapter_id/lessons/:lesson_id/preview", lessonHandler.UpdateLessonPreview)
		course.PUT("/:id/chapters/:chapter_id/lessons/reorder", lessonHandler.ReorderLesson)
		course.DELETE("/:id/chapters/:chapter_id/lessons/:lesson_id", lessonHandler.DeleteLesson)
	}

	authQuiz := api.Group("/quizzes").Use(authMiddleware(token))
	{
		authQuiz.POST(":id/questions", quizHandler.CreateQuestion)
		authQuiz.PUT(":id/questions/:ques_id", quizHandler.UpdateQuestion)
		authQuiz.DELETE(":id/questions/:ques_id", quizHandler.DeleteQuestionById)
		authQuiz.POST(":id/play-quiz", quizHandler.InsertQuizAnswers)
		authQuiz.GET(":id/evaluate-quiz", quizHandler.QuizScoring)
		// authQuiz.GET("questions/:lesson_id", quizHandler.GetQuzDetailsFromLessonID)
	}

	return &Router{
		router,
	}, nil

}
