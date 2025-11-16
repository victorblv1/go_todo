package models

type Todo struct {
	ID        int64  `json:"id"`
	Title     string `json:"text"`
	Completed bool   `json:"completed"`
}
