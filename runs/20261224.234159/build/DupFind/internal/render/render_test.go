package render

import (
	"bytes"
	"encoding/csv"
	"reflect"
	"strings"
	"testing"

	"dupfind/internal/group"
)

func parse(t *testing.T, s string) [][]string {
	t.Helper()
	rows, err := csv.NewReader(strings.NewReader(s)).ReadAll()
	if err != nil {
		t.Fatalf("output is not valid CSV: %v (%q)", err, s)
	}
	return rows
}

func sampleGroups() []group.Group {
	return []group.Group{
		{Number: 1, Size: 1000, Digest: "aa", Paths: []string{"big/a.bin", "big/b.bin"}},
		{Number: 2, Size: 9, Digest: "bb", Paths: []string{"music/song,live.mp3", "music/song.mp3", "x\"y.txt"}},
	}
}

func TestTotalsSumsGroupsFilesAndBytes(t *testing.T) {
	groups, files, reclaim := Totals(sampleGroups())
	if groups != 2 || files != 3 || reclaim != 1000+18 {
		t.Fatalf("Totals = %d,%d,%d, want 2,3,1018", groups, files, reclaim)
	}
}

func TestTotalsEmptyIsZero(t *testing.T) {
	g, f, r := Totals(nil)
	if g != 0 || f != 0 || r != 0 {
		t.Fatalf("Totals(nil) = %d,%d,%d, want 0,0,0", g, f, r)
	}
}

func TestListingHeaderAndRows(t *testing.T) {
	var buf bytes.Buffer
	if err := Listing(&buf, sampleGroups()); err != nil {
		t.Fatalf("Listing: %v", err)
	}
	rows := parse(t, buf.String())
	want := [][]string{
		{"group", "size", "sha256", "path"},
		{"1", "1000", "aa", "big/a.bin"},
		{"1", "1000", "aa", "big/b.bin"},
		{"2", "9", "bb", "music/song,live.mp3"},
		{"2", "9", "bb", "music/song.mp3"},
		{"2", "9", "bb", "x\"y.txt"},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows = %q, want %q", rows, want)
	}
}

func TestListingQuotesRFC4180Fields(t *testing.T) {
	var buf bytes.Buffer
	if err := Listing(&buf, sampleGroups()); err != nil {
		t.Fatalf("Listing: %v", err)
	}
	rows := parse(t, buf.String())
	if rows[3][3] != "music/song,live.mp3" || rows[5][3] != "x\"y.txt" {
		t.Fatalf("quoted fields did not round-trip: %q", rows)
	}
}

func TestListingNoGroupsWritesHeaderOnly(t *testing.T) {
	var buf bytes.Buffer
	if err := Listing(&buf, nil); err != nil {
		t.Fatalf("Listing: %v", err)
	}
	rows := parse(t, buf.String())
	if !reflect.DeepEqual(rows, [][]string{{"group", "size", "sha256", "path"}}) {
		t.Fatalf("rows = %q, want header only", rows)
	}
}

func TestSummaryHeaderAndTotals(t *testing.T) {
	var buf bytes.Buffer
	if err := Summary(&buf, sampleGroups()); err != nil {
		t.Fatalf("Summary: %v", err)
	}
	rows := parse(t, buf.String())
	want := [][]string{
		{"groups", "duplicate_files", "reclaimable_bytes"},
		{"2", "3", "1018"},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows = %q, want %q", rows, want)
	}
}

func TestSummaryZeroRowWithNoGroups(t *testing.T) {
	var buf bytes.Buffer
	if err := Summary(&buf, nil); err != nil {
		t.Fatalf("Summary: %v", err)
	}
	rows := parse(t, buf.String())
	want := [][]string{{"groups", "duplicate_files", "reclaimable_bytes"}, {"0", "0", "0"}}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows = %q, want %q", rows, want)
	}
}
