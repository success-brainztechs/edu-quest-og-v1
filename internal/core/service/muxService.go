package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/brainztechs/edu-quest/internal/core/util"
	muxgo "github.com/muxinc/mux-go"
)

func ptr(s string) *string {
	return &s
}

type muxService struct {
	api           *muxgo.APIClient
	lessonService port.LessonService
	CourseService port.CourseService
	UserService   port.UserService
}

func NewMuxService(ls port.LessonService, csv port.CourseService, usv port.UserService) *muxService {

	tokenID := os.Getenv("MUX_TOKEN_ID")
	tokenSecret := os.Getenv("MUX_TOKEN_SECRET")

	apiClient := muxgo.NewAPIClient(muxgo.NewConfiguration(muxgo.WithBasicAuth(tokenID, tokenSecret)))

	return &muxService{
		api:           apiClient,
		lessonService: ls,
		CourseService: csv,
		UserService:   usv,
	}
}

func (s *muxService) CreateUploadURL(ctx context.Context, videoType string) (*domain.UploadURL, error) {
	req := muxgo.CreateUploadRequest{
		NewAssetSettings: muxgo.CreateAssetRequest{
			PlaybackPolicy: []muxgo.PlaybackPolicy{muxgo.PUBLIC},
			Passthrough:    videoType,
		},

		CorsOrigin: "*",
		Timeout:    3600,
	}
	upload, err := s.api.DirectUploadsApi.CreateDirectUpload(req)
	if err != nil {
		fmt.Println("Error creating upload URL:", err)
		return nil, err
	}
	if upload.Data.Id == "" || upload.Data.Url == "" {
		return nil, fmt.Errorf("invalid response: missing ID or URL")
	}
	return &domain.UploadURL{
		ID:  upload.Data.Id,
		URL: upload.Data.Url,
	}, nil
}

func (s *muxService) HandleWebhook(ctx context.Context, payload []byte) error {
	var event domain.MuxWebhookEvent

	if err := json.Unmarshal(payload, &event); err != nil {
		return err
	}
	fmt.Println("CHECKPOINT 1")
	switch event.Type {
	case "video.asset.ready":
		fmt.Println("CHECKPOINT 2")
		asset := event.Data
		if len(asset.PlaybackIDs) == 0 {
			return errors.New("no playback ID")
		}
		playback := asset.PlaybackIDs[0]
		fmt.Println("PASSTHROUGH", asset.Passthrough)
		switch asset.Passthrough {
		case "video_lesson":
			fmt.Println("CHECKPOINT 3")
			vid := &domain.Video{
				AssetID:    asset.ID,
				UploadID:   asset.UploadID,
				Duration:   asset.Duration,
				PlaybackID: playback.ID,
			}

			vid.Duration = roundFloat(vid.Duration, 0)
			video, err := s.lessonService.UpdateMuxData(ctx, vid)

			if err != nil {

				return err
			}
			lesson_duration := util.SecondsToDurationFormat(video.Duration)

			err = s.lessonService.UpdateLessonDuration(ctx, lesson_duration, vid.LessonID)

			if err != nil {

				return err
			}

			courseID, err := s.lessonService.GetCourseIDFromLessonID(ctx, video.LessonID)
			if err != nil {

				return err
			}
			courseDuration, err := s.CourseService.CalculateCourseDuration(ctx, courseID)
			if err != nil {

				return err
			}

			return s.CourseService.UpdateCourseDuration(ctx, courseDuration, courseID)

		case "intro_video":
			fmt.Println("CHECKPOINT 4")
			vid := &domain.IntroVideo{
				AssetID:    asset.ID,
				UploadID:   asset.UploadID,
				Duration:   asset.Duration,
				PlaybackID: playback.ID,
			}
			fmt.Println("CHECKPOINT 5")
			vid.Duration = roundFloat(vid.Duration, 0)

			_, err := s.UserService.UpdateMuxData(ctx, vid)
			fmt.Println("CHECKPOINT 6")
			if err != nil {
				fmt.Println("CHECKPOINT 7")
				return err
			}
			return nil
		}
	}
	return nil
}
