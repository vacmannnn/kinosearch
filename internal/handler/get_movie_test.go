package handler

import (
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/vacmannnn/kinosearch/internal/domain"
)

func TestMovieResponseMetadata(t *testing.T) {
	genre := "романтическая комедия"
	duration := int32(112)
	wikidataID := "Q123"
	posterURL := "https://images.example.org/poster.jpg"
	rating := 8.3

	tests := []struct {
		name  string
		movie domain.Movie
		want  string
	}{
		{
			name:  "film without metadata",
			movie: domain.Movie{ID: 101, Title: "Example", Year: 2012, Director: "Director"},
			want:  `{"id":101,"title":"Example","year":2012,"director":"Director"}`,
		},
		{
			name: "film with metadata",
			movie: domain.Movie{
				ID:              1,
				Title:           "Example",
				Year:            2012,
				Director:        "Director",
				Genre:           &genre,
				DurationMinutes: &duration,
				WikidataID:      &wikidataID,
				PosterImageURL:  &posterURL,
				Ratings:         &rating,
			},
			want: `{"id":1,"title":"Example","year":2012,"director":"Director","genre":"романтическая комедия","duration_minutes":112,"wikidata_id":"Q123","poster_image_url":"https://images.example.org/poster.jpg","ratings":8.3}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			if err := writeMovie(w, tt.movie); err != nil {
				t.Fatal(err)
			}
			if got := w.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
				t.Fatalf("Content-Type = %q", got)
			}
			body := strings.TrimSuffix(w.Body.String(), "\n")
			if !utf8.ValidString(body) || body != tt.want {
				t.Fatalf("response = %s, want %s", body, tt.want)
			}
		})
	}
}
