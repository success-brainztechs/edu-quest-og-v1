-- +goose Up
-- +goose StatementBegin
CREATE TABLE instructor_intro_videos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    instructor_profile_id UUID NOT NULL,
    introduction_video_url TEXT,
    upload_id TEXT,
    asset_id TEXT,
    playback_id TEXT,
    duration DOUBLE PRECISION,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP,

    CONSTRAINT fk_instructor_intro_videos
        FOREIGN KEY (instructor_profile_id)
        REFERENCES instructor_profile(id)
        ON DELETE CASCADE,
    CONSTRAINT uq_instructor_video UNIQUE (instructor_profile_id, id)
);

ALTER TABLE instructor_profile
    DROP COLUMN IF EXISTS introduction_video_url,
    ADD COLUMN video_id UUID,
    ADD CONSTRAINT fk_instructor_profile_video
        FOREIGN KEY (video_id)
        REFERENCES instructor_intro_videos(id)
        ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE instructor_profile
    DROP CONSTRAINT IF EXISTS fk_instructor_profile_video,
    DROP COLUMN IF EXISTS video_id,
    ADD COLUMN introduction_video_url TEXT;
    
DROP TABLE IF EXISTS instructor_intro_videos;
-- +goose StatementEnd
