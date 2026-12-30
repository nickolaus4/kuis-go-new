package youtube

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"testing"

	"mathsmp/backend/internal/httpx"
)

type testCase struct {
	Input    string  `json:"input"`
	Expected *string `json:"expected"`
	Note     string  `json:"note"`
}

func loadCases(t testing.TB) []testCase {
	raw, err := os.ReadFile("../../../testdata/youtube_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []testCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 25 {
		t.Fatalf("fixture hanya %d kasus", len(cases))
	}
	return cases
}

func TestNormalize(t *testing.T) {
	for _, tc := range loadCases(t) {
		want, invalid := "", false
		if tc.Expected != nil {
			want = *tc.Expected
		}
		if want == "INVALID" {
			want, invalid = "", true
		}
		got, err := Normalize(tc.Input)
		if got != want || errors.Is(err, ErrInvalidYouTube) != invalid {
			t.Errorf("%s: Normalize(%q) = %q, %v", tc.Note, tc.Input, got, err)
		}
	}
}

func TestField(t *testing.T) {
	if id, err := Field("v", " "); id != nil || err != nil {
		t.Fatalf("kosong: %v, %v", id, err)
	}
	var appErr *httpx.AppError
	_, err := Field("v", "https://vimeo.com/123")
	if !errors.As(err, &appErr) || appErr.Status != http.StatusUnprocessableEntity || appErr.Details[0].Field != "v" {
		t.Fatalf("invalid: %v", err)
	}
}

func FuzzNormalize(f *testing.F) {
	for _, tc := range loadCases(f) {
		f.Add(tc.Input)
	}
	f.Fuzz(func(t *testing.T, in string) {
		if id, err := Normalize(in); id != "" && (err != nil || !idRe.MatchString(id)) {
			t.Fatalf("Normalize(%q) = %q, %v", in, id, err)
		}
	})
}
