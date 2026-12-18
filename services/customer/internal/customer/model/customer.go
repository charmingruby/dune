package model

type Customer struct {
	ID       string `db:"id"       json:"id"`
	Name     string `db:"name"     json:"name"`
	Email    string `db:"email"    json:"email"`
	Document string `db:"document" json:"document"`
}
