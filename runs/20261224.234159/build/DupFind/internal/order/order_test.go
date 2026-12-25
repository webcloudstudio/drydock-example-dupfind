package order

import (
	"reflect"
	"testing"

	"dupfind/internal/group"
)

func mk(digest string, size int64, paths ...string) group.Group {
	return group.Group{Size: size, Digest: digest, Paths: append([]string(nil), paths...)}
}

func numbersAndDigests(gs []group.Group) ([]int, []string) {
	nums := make([]int, len(gs))
	digests := make([]string, len(gs))
	for i, g := range gs {
		nums[i] = g.Number
		digests[i] = g.Digest
	}
	return nums, digests
}

func TestSortByReclaimableThenDigest(t *testing.T) {
	// reclaimable: "bb" 100*1=100, "aa" 10*2=20, "cc" 100*1=100, "dd" 5*1=5
	gs := []group.Group{
		mk("dd", 5, "d1", "d2"),
		mk("cc", 100, "c1", "c2"),
		mk("aa", 10, "a1", "a2", "a3"),
		mk("bb", 100, "b1", "b2"),
	}
	got := Sort(gs)
	nums, digests := numbersAndDigests(got)
	wantDigests := []string{"bb", "cc", "aa", "dd"}
	wantNums := []int{1, 2, 3, 4}
	if !reflect.DeepEqual(digests, wantDigests) {
		t.Fatalf("digest order = %v, want %v", digests, wantDigests)
	}
	if !reflect.DeepEqual(nums, wantNums) {
		t.Fatalf("numbers = %v, want %v", nums, wantNums)
	}
}

func TestSortPathsByteOrder(t *testing.T) {
	gs := []group.Group{mk("h", 1, "b.txt", "a-b.txt", "a b.txt", "a.txt", "a_b.txt")}
	got := Sort(gs)
	want := []string{"a b.txt", "a-b.txt", "a.txt", "a_b.txt", "b.txt"}
	if !reflect.DeepEqual(got[0].Paths, want) {
		t.Fatalf("paths = %q, want %q", got[0].Paths, want)
	}
}

func TestSortEmptyInput(t *testing.T) {
	if got := Sort(nil); len(got) != 0 {
		t.Fatalf("Sort(nil) = %v, want empty", got)
	}
}

func TestSortSingleGroupIsNumberedOne(t *testing.T) {
	got := Sort([]group.Group{mk("x", 3, "p", "q")})
	if len(got) != 1 || got[0].Number != 1 {
		t.Fatalf("got %+v, want one group numbered 1", got)
	}
}

func TestSortDoesNotAddOrRemovePaths(t *testing.T) {
	gs := []group.Group{mk("x", 3, "p", "q"), mk("y", 9, "r", "s", "t")}
	got := Sort(gs)
	total := 0
	for _, g := range got {
		total += len(g.Paths)
	}
	if total != 5 || len(got) != 2 {
		t.Fatalf("groups=%d paths=%d, want 2 groups and 5 paths", len(got), total)
	}
}

func TestSortIsIdempotent(t *testing.T) {
	gs := []group.Group{mk("aa", 10, "a2", "a1"), mk("bb", 100, "b2", "b1")}
	once := Sort(gs)
	snapshot := append([]group.Group(nil), once...)
	twice := Sort(once)
	if !reflect.DeepEqual(twice, snapshot) {
		t.Fatalf("second sort changed result: %+v, want %+v", twice, snapshot)
	}
}

func TestSortTieOnReclaimableUsesDigestNotSize(t *testing.T) {
	// Both reclaim 60 bytes; "m" has the smaller digest and must come first.
	gs := []group.Group{mk("z", 20, "p", "q", "r", "s"), mk("m", 30, "p", "q", "r")}
	got := Sort(gs)
	if got[0].Digest != "m" || got[1].Digest != "z" {
		t.Fatalf("order = %s,%s, want m,z", got[0].Digest, got[1].Digest)
	}
}
