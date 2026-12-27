package npmgraph

import "testing"

func TestNormalizePerson(t *testing.T) {
	got := NormalizePerson("A. Dev <a@example.org> (https://author.example)")
	want := Person{Name: "A. Dev", Email: "a@example.org", URL: "https://author.example"}
	if got != want {
		t.Fatalf("%+v != %+v", got, want)
	}
	if got := NormalizePerson(""); got != (Person{}) {
		t.Fatal(got)
	}
}

func TestNormalizePersonObject(t *testing.T) {
	got := NormalizePerson(map[string]any{"name": " Dev ", "mail": "dev@example.test", "web": "https://author.example"})
	want := Person{Name: "Dev", Email: "dev@example.test", URL: "https://author.example"}
	if got != want {
		t.Fatalf("%+v != %+v", got, want)
	}
}
