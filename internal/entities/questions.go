package entities

type Question struct {
	ID           int      `json:"id"`
	QuestionText string   `json:"question_text"`
	Options      []Option `json:"options"`
}
