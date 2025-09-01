package entity

type People struct {
	ID        uint `gorm:"primary_key; auto_increment"`
	Name      string
	Email     string
	Password  string
	Address   string
	HandPhone string
	CodePos   string
}