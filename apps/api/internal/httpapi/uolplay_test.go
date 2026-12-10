package httpapi

import (
	"slices"
	"testing"
)

func TestSplitSentences(t *testing.T) {
	got := splitSentences(`Uma noite destas, vindo da cidade para o Engenho Novo, encontrei no trem da Central um rapaz aqui do bairro. O Dr. Bacamarte sorriu! "Vá-se embora", disse ele. E então… nada?`)
	want := []string{
		"Uma noite destas, vindo da cidade para o Engenho Novo, encontrei no trem da Central um rapaz aqui do bairro.",
		"O Dr. Bacamarte sorriu!",
		`"Vá-se embora", disse ele.`,
		"E então… nada?",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestSentencesShareTime(t *testing.T) {
	s := sentencesOf([]passageDTO{{Start: 10, End: 20, Text: "Abc. Abc.", Chapter: 2}})
	if len(s) != 2 || s[0].Start != 10 || s[0].End != 15 || s[1].End != 20 || s[1].Chapter != 2 {
		t.Fatalf("got %+v", s)
	}
}

func TestLabel(t *testing.T) {
	for _, c := range [][3]string{{"microbook", "romance", "resumo"}, {"audiobook", "conto", "conto"}, {"audiobook", "novela", "audiolivro"}, {"documentary", "", "documentário"}} {
		if got := label(c[0], c[1]); got != c[2] {
			t.Errorf("label(%s,%s) = %s", c[0], c[1], got)
		}
	}
}
