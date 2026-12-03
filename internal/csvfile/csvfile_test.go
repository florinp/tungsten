package csvfile

import (
	"bytes"
	"encoding/csv"
	"slices"
	"testing"
)

func TestChunksFindWhereEachChunkStarts(t *testing.T) {
	data := "\xEF\xBB\xBFname, slug \n" +
		"a,1\n" +
		"\"b\nwith a newline\",2\n" +
		",\n" +
		"c,3\n" +
		"d,4\n" +
		"e,5\n"
	header, rows, offsets, err := Chunks(bytes.NewReader([]byte(data)), 2)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(header, []string{"name", "slug"}) || rows != 5 || len(offsets) != 3 {
		t.Fatalf("header %q, %d rows, offsets %v", header, rows, offsets)
	}
	var firsts []string
	for _, at := range offsets {
		r := csv.NewReader(bytes.NewReader([]byte(data[at:])))
		r.FieldsPerRecord = -1
		row, err := r.Read()
		if err != nil {
			t.Fatal(err)
		}
		firsts = append(firsts, row[0])
	}
	if !slices.Equal(firsts, []string{"a", "c", "e"}) {
		t.Errorf("the chunks start at %q, want a, c and e", firsts)
	}
}

func TestEscapeDefusesFormulas(t *testing.T) {
	for in, want := range map[string]string{"=1+1": "'=1+1", "+A1": "'+A1", "-x": "'-x", "@SUM": "'@SUM", "plain": "plain", "": "", "-5": "-5", "+1.5": "+1.5"} {
		if got := Escape(in); got != want {
			t.Errorf("Escape(%q) = %q, want %q", in, got, want)
		}
	}
}
