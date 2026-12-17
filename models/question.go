package models

type QuestionType struct {
	Id   int
	Name string
}

type Question struct {
	Id             int
	WorkId         int
	QuestionTypeId int
	Question       string
}
