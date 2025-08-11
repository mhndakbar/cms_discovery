package domain

type Page struct {
	Limit  int
	Offset int
}

type ShowFilter struct {
	Type     *ShowType
	Keyword  *string
	Category *string
	Language *string
}
