package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	palette "github.com/lukasschwab/go-palette"
)

func TestSearch(t *testing.T) {
	for _, tc := range []struct {
		query string
		want  []palette.Result
	}{
		{"ATLAS", []palette.Result{{Label: "An early atlas of the night sky — Public Domain Review", Href: "public-domain.html"}}},
		{"a", nil},
		{"unmatched", nil},
	} {
		t.Run(tc.query, func(t *testing.T) {
			res := httptest.NewRecorder()
			search(res, httptest.NewRequest(http.MethodGet, "/search?q="+tc.query, nil))
			var got []palette.Result
			if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got == nil || len(got) != len(tc.want) || (len(got) > 0 && got[0] != tc.want[0]) {
				t.Errorf("got %s; want an array with %v", res.Body.String(), tc.want)
			}
		})
	}
}
