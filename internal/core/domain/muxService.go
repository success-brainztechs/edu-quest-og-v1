package domain

type UploadURL struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

type MuxWebhookEvent struct {
	Type string       `json:"type"`
	Data MuxAssetData `json:"data"`
}

type MuxAssetData struct {
	ID       string  `json:"id"`        // Mux asset ID
	UploadID string  `json:"upload_id"` // Direct upload ID
	Duration float64 `json:"duration"`  // Seconds
	// array of playback ids
	PlaybackIDs []PlaybackEntry `json:"playback_ids"`
	Passthrough string          `json:"passthrough"`
}

type PlaybackEntry struct {
	ID     string `json:"id"`
	Policy string `json:"policy"`
}
