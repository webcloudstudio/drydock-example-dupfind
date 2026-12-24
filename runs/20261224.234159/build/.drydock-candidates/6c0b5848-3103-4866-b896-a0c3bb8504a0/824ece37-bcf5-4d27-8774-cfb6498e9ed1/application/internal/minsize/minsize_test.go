package minsize

import (
	"reflect"
	"testing"

	"dupfind/internal/scan"
)

func TestFilterKeepsAtLeastMinimum(t *testing.T) {
	input := []scan.Entry{
		{Path: "below.txt", Size: 4},
		{Path: "equal.txt", Size: 10},
		{Path: "above.txt", Size: 11},
	}
	got := Filter(input, 10)
	want := []scan.Entry{
		{Path: "equal.txt", Size: 10},
		{Path: "above.txt", Size: 11},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Filter(min=10) = %+v, want %+v", got, want)
	}
}

func TestFilterExcludesZeroByteFiles(t *testing.T) {
	input := []scan.Entry{
		{Path: "empty.txt", Size: 0},
		{Path: "one.txt", Size: 1},
	}
	got := Filter(input, 1)
	want := []scan.Entry{{Path: "one.txt", Size: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Filter(min=1) = %+v, want %+v", got, want)
	}

	// A zero-byte file must not be admitted even when the minimum is zero or negative.
	got = Filter([]scan.Entry{{Path: "empty.txt", Size: 0}}, 0)
	if len(got) != 0 {
		t.Fatalf("Filter(min=0) kept zero-byte file: %+v", got)
	}
}

func TestFilterEmptyInput(t *testing.T) {
	if got := Filter(nil, 1); len(got) != 0 {
		t.Fatalf("Filter(nil) = %+v, want empty", got)
	}
}

func TestFilterPreservesOrderAndInput(t *testing.T) {
	input := []scan.Entry{
		{Path: "c.txt", Size: 3},
		{Path: "a.txt", Size: 1},
		{Path: "b.txt", Size: 2},
	}
	snapshot := append([]scan.Entry(nil), input...)
	got := Filter(input, 2)
	want := []scan.Entry{
		{Path: "c.txt", Size: 3},
		{Path: "b.txt", Size: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Filter = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(input, snapshot) {
		t.Fatalf("Filter modified its input: %+v, want %+v", input, snapshot)
	}
}
