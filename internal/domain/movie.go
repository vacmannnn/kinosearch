package domain

type Movie struct {
	ID              int32
	Title           string
	Year            int32
	Director        string
	Genre           *string
	DurationMinutes *int32
	WikidataID      *string
	PosterImageURL  *string
	Ratings         *float64
}
