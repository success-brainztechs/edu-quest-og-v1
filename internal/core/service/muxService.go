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
}

func NewMuxService(ls port.LessonService, csv port.CourseService) *muxService {

	tokenID := os.Getenv("MUX_TOKEN_ID")
	tokenSecret := os.Getenv("MUX_TOKEN_SECRET")

	apiClient := muxgo.NewAPIClient(muxgo.NewConfiguration(muxgo.WithBasicAuth(tokenID, tokenSecret)))

	return &muxService{
		api:           apiClient,
		lessonService: ls,
		CourseService: csv,
	}
}

func (s *muxService) CreateUploadURL(ctx context.Context) (*domain.UploadURL, error) {
	req := muxgo.CreateUploadRequest{
		NewAssetSettings: muxgo.CreateAssetRequest{
			PlaybackPolicy: []muxgo.PlaybackPolicy{muxgo.PUBLIC},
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

	switch event.Type {
	case "video.asset.ready":
		asset := event.Data
		if len(asset.PlaybackIDs) == 0 {
			return errors.New("no playback ID")
		}
		playback := asset.PlaybackIDs[0]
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

		err = s.CourseService.UpdateCourseDuration(ctx, courseDuration, courseID)
		if err != nil {

			return err
		}
	}
	return nil
}
