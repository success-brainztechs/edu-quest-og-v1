package service_test

// import (
// 	"context"
// 	"testing"
// 	"time"

// 	"github.com/brianvoe/gofakeit"
// 	"github.com/golang/mock/gomock"
// 	"github.com/google/uuid"
// 	"github.com/brainztechs/edu-quest/internal/core/domain"
// 	"github.com/brainztechs/edu-quest/internal/core/port/mock"
// 	"github.com/brainztechs/edu-quest/internal/core/service"
// )

// type registerCourseTestedInput struct {
// 	course *domain.Courses
// }
// type registerCourseTestOutput struct {
// 	course *domain.Courses
// 	err    error
// }

// func TestCourseService(t *testing.T) {
// 	ctx := context.Background()
// 	categoryId := uuid.MustParse("3e1a5cb9-2e63-4225-bb5e-95508f7e49d9")
// 	courseTitle := gofakeit.Name()
// 	courseDescription := gofakeit.Name()
// 	courseLevel := gofakeit.Name()
// 	coverImage := gofakeit.URL()
// 	courseCreatedBy := uuid.New()

// 	UserInput := &domain.Courses{
// 		CourseTitle:       courseTitle,
// 		CourseDescription: courseDescription,
// 		CourseLevel:       courseLevel,
// 		CoverImage:        coverImage,
// 		CreatedBy:         courseCreatedBy,
// 		CategoryId:        categoryId,
// 	}

// 	userOutput := &domain.Courses{
// 		ID:                uuid.New(),
// 		CourseTitle:       courseTitle,
// 		CourseDescription: courseDescription,
// 		CourseLevel:       courseLevel,
// 		CoverImage:        coverImage,
// 		CreatedBy:         courseCreatedBy,
// 		CategoryId:        categoryId,
// 		CreatedAt:         time.Now(),
// 	}

// 	testCases := []struct {
// 		desc     string
// 		mocks    func(courseRepo *mock.MockCourseRepository)
// 		input    registerCourseTestedInput
// 		expected registerCourseTestOutput
// 	}{
// 		{
// 			desc: "Success",
// 			mocks: func(courseRepo *mock.MockCourseRepository) {
// 				courseRepo.EXPECT().
// 					GetCategoryIdByCategoryName(ctx, "Technology").
// 					Return(categoryId, nil)

// 				courseRepo.EXPECT().
// 					CreateCourse(ctx, gomock.Any()).
// 					Return(userOutput, nil)
// 			},
// 			input: registerCourseTestedInput{
// 				course: UserInput,
// 			},
// 			expected: registerCourseTestOutput{
// 				course: userOutput,
// 				err:    nil,
// 			},
// 		},
// 	}

// 	for _, tc := range testCases {
// 		t.Run(tc.desc, func(t *testing.T) {
// 			ctrl := gomock.NewController(t)
// 			defer ctrl.Finish()
// 			courseRepo := mock.NewMockCourseRepository(ctrl)
// 			tc.mocks(courseRepo)

// 			// Create the service instance
// 			service := service.NewCourseService(courseRepo)

// 			// Call the service function
// 			actualCourse, actualErr := service.RegisterCourse(ctx, tc.input.course)

// 			// Assertions
// 			if actualErr != tc.expected.err {
// 				t.Errorf("expected error %v, got %v", tc.expected.err, actualErr)
// 			}
// 			if actualCourse.CourseTitle != tc.expected.course.CourseTitle {
// 				t.Errorf("expected course title %v, got %v", tc.expected.course.CourseTitle, actualCourse.CourseTitle)
// 			}
// 		})
// 	}
// }
