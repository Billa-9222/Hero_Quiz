package entities

type User struct {
	Nickname string `json:"nickname"`
	Answers []int `json:"answers"`
}