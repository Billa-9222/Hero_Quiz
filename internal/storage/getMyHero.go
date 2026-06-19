package storage

import (
	"hero_quiz/internal/entities"
	"hero_quiz/pkg/database"
)

func GetMyHero(user entities.User) (result entities.Result, err error) {
	db := database.DB()

	points := make(map[int]int)

	for _, answerID := range user.Answers{
		var heroID int
		err = db.QueryRow("select hero_id from options where id = $1", answerID).Scan(&heroID)
		if err != nil{
			return result, err
		} 
		points[heroID]++
	}

	winnerID := 0 
	maxPoint := 0
	for heroID, point := range points{
		if point > maxPoint{
			maxPoint = point
			winnerID = heroID
		}
	}


	var heroName, description, image string
	err = db.QueryRow("select name, description, image from heroes where id  = $1", winnerID).Scan(&heroName, &description, &image)
	if err != nil {
		return result, err
	}

	result.Nickname = user.Nickname
	result.HeroID = winnerID
	result.HeroName = heroName
	result.Description = description
	result.Image = image
	
	err = db.QueryRow("insert into results (nickname, hero_id) values ($1, $2) returning id, taken_at", result.Nickname, result.HeroID).Scan(&result.ID, &result.TakenAt)
	if err != nil {
		return result, err
	}

	return result, nil
}