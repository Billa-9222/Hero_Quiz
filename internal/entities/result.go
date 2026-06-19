package entities

import (
	"time"
)

type Result struct {
	ID       string    `json:"id"`
	Nickname string    `json:"nickname"`
	HeroID   int       `json:"hero_id"`
	HeroName string     `json:"hero_name"`
	Description string  `json:"description"`
	Image  string       `json:"image"`
	TakenAt  time.Time `json:"taken_at"`
}
