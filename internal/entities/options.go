package entities

type Option struct {
	ID         int    `json:"id"`
	QuestionID int    `json:"question_id"`
	OptionText string `json:"option_text"`
	HeroID     int    `json:"hero_id"`
}
