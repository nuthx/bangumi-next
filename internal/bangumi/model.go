package bangumi

type Related struct {
	ID                           int
	Name, NameCN, Date, Platform string
	Type                         int
}

type Anime struct {
	ID                                       int
	JP, CN, First, Platform, Date, End, Week string
	Episodes                                 int
	Score                                    float64
	Related                                  []Related
}
