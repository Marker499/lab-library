package models

type Work struct {
	Id        int
	Name      string
	SubjectId int
}

type FullWork struct {
	Work,
	questions []Question
}
