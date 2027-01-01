// Package seed mengisi data contoh khusus development.
package seed

import (
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// SampleVideoID: video contoh dokumentasi YouTube IFrame API; nanti diganti guru.
const SampleVideoID = "M7lc1UVf-VE"

// Question adalah satu soal contoh. Key = indeks opsi benar (mulai 0).
type Question struct {
	Difficulty  string
	Text        string
	Options     []string
	Key         int
	Explanation string
	Draft       bool
	Image       bool
}

// Chapter adalah satu bab contoh.
type Chapter struct {
	Grade       int16
	Title       string
	Description string
	Draft       bool
	Subchapters []Subchapter
}

// Subchapter adalah satu subbab contoh. Nilai nol HideAnswers berarti kunci ditampilkan.
type Subchapter struct {
	Title            string
	Summary          string
	Video            bool
	Draft            bool
	TimeLimitMinutes int
	HideAnswers      bool
	Questions        []Question
}

// q membuat soal terbit; options dipisah "|".
func q(difficulty, text, options string, key int, explanation string) Question {
	return Question{Difficulty: difficulty, Text: text, Options: strings.Split(options, "|"), Key: key, Explanation: explanation}
}

func draft(x Question) Question { x.Draft = true; return x }

// Chapters mengembalikan semua bab contoh berurutan per kelas.
func Chapters() []Chapter {
	all := append(grade7(), grade8()...)
	return append(all, grade9()...)
}

var namespace = uuid.MustParse("6f1c2b9e-4a7d-4c1e-9b3a-2d5e8f0a1c42")

func fixedID(parts ...string) uuid.UUID {
	return uuid.NewSHA1(namespace, []byte(strings.Join(parts, "/")))
}

// ID mengembalikan UUID tetap bab.
func (c Chapter) ID() uuid.UUID { return fixedID("bab", c.Title) }

// ID mengembalikan UUID tetap subbab. Awalan "chapter" dipertahankan agar cocok dengan DB dev hasil migrasi.
func (s Subchapter) ID() uuid.UUID { return fixedID("chapter", s.Title) }

// QuestionID mengembalikan UUID tetap soal ke-i (mulai 0) pada subbab.
func (s Subchapter) QuestionID(i int) uuid.UUID { return fixedID("question", s.Title, strconv.Itoa(i)) }

// OptionID mengembalikan UUID tetap opsi ke-j pada soal ke-i; dipakai E2E untuk menjawab deterministik.
func (s Subchapter) OptionID(i, j int) uuid.UUID {
	return fixedID("option", s.Title, strconv.Itoa(i), strconv.Itoa(j))
}
