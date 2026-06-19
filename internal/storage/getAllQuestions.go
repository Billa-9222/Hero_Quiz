package storage

import (
	"hero_quiz/internal/entities"
	"hero_quiz/pkg/database"
	responses "hero_quiz/pkg/errors"
)

func GetAllQuestions() (questions []entities.Question, err error) {
	db := database.DB()

	rows, err:= db.Query("select id, question_text from questions")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next(){
		var question entities.Question
		err = rows.Scan(&question.ID, &question.QuestionText)
		if err != nil {
			return nil, err
		}

		optionRows, err := db.Query("select id, option_text, hero_id from options where question_id = $1", question.ID)
		if err != nil{
			return nil, err
		}
		defer optionRows.Close()

		for optionRows.Next(){
			var option entities.Option
			err = optionRows.Scan(&option.ID, &option.OptionText, &option.HeroID)
			if err != nil {
				return nil, err
			}
			question.Options = append(question.Options, option)
		}

		questions = append(questions, question)
	}
	if len(questions) == 0 {
		return nil, responses.NotFound
	}

	return questions, nil

	

}