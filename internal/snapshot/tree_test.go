package snapshot

import (
	"reflect"
	"testing"
)

func TestTreePutsEachBranchAfterItsParent(t *testing.T) {
	for _, c := range []struct {
		name          string
		ids, parents  []string
		order, depths []int
	}{
		{"none", nil, nil, nil, nil},
		{"no branches", []string{"a", "b"}, []string{"", ""}, []int{0, 1}, []int{0, 0}},
		{"a branch listed first", []string{"k", "a", "b"}, []string{"a", "", ""}, []int{1, 0, 2}, []int{0, 1, 0}},
		{"a branch of a branch", []string{"g", "k", "a"}, []string{"k", "a", ""}, []int{2, 1, 0}, []int{0, 1, 2}},
		{"two branches keep their order", []string{"a", "k2", "b", "k1"}, []string{"", "a", "", "a"}, []int{0, 1, 3, 2}, []int{0, 1, 1, 0}},
		{"a parent not listed", []string{"k", "a"}, []string{"gone", ""}, []int{0, 1}, []int{0, 0}},
		{"itself", []string{"a"}, []string{"a"}, []int{0}, []int{0}},
		{"a loop", []string{"a", "b"}, []string{"b", "a"}, []int{0, 1}, []int{0, 1}},
	} {
		order, depth := Tree(len(c.ids), func(i int) string { return c.ids[i] }, func(i int) string { return c.parents[i] })
		if !reflect.DeepEqual(order, c.order) || !reflect.DeepEqual(depth, c.depths) {
			t.Errorf("%s: order %v depth %v, want %v %v", c.name, order, depth, c.order, c.depths)
		}
	}
}
