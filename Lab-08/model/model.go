// Package model описує повідомлення, що передаються через чергу.
package model

import "time"

// VideoTask — завдання на підготовку HLS-потоку.
type VideoTask struct {
	ID         string    `json:"id"`
	Filename   string    `json:"filename"`
	Resolution string    `json:"resolution"`
	CreatedAt  time.Time `json:"created_at"`
}

// SupportedResolutions — дозволені цільові роздільні здатності.
var SupportedResolutions = map[string]bool{
	"360p":  true,
	"480p":  true,
	"720p":  true,
	"1080p": true,
}

// Valid перевіряє коректність завдання.
func (t VideoTask) Valid() bool {
	return t.ID != "" && t.Filename != "" && SupportedResolutions[t.Resolution]
}
