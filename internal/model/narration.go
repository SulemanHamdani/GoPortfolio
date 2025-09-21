package model

import "time"

type Narration struct {
	ID                 int       `gorm:"primaryKey" json:"id"`
	NarrationJsonPath  string    `gorm:"not null" json:"narration_json_path"`
	NarrationAudioPath string    `gorm:"not null" json:"narration_audio_path"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}
