package snapshot

// Tree orders a list so that each Branch comes right after its parent, when the parent is in the list: the sessions whose parent is not in
// it keep their order, and the Branches of a session follow it in theirs. order holds the indexes into the list, and depth how many
// parents above each one are in the list. A loop of parents, which only a hand-edited file can make, starts at its first member in the
// list, with the rest under it.
func Tree(n int, id, parent func(i int) string) (order, depth []int) {
	at := make(map[string]int, n)
	for i := range n {
		at[id(i)] = i
	}
	kids := make(map[int][]int)
	roots := []int{}
	for i := range n {
		if p, ok := at[parent(i)]; ok && parent(i) != "" && p != i {
			kids[p] = append(kids[p], i)
		} else {
			roots = append(roots, i)
		}
	}
	done := make([]bool, n)
	var walk func(i, d int)
	walk = func(i, d int) {
		if done[i] {
			return
		}
		done[i] = true
		order, depth = append(order, i), append(depth, d)
		for _, k := range kids[i] {
			walk(k, d+1)
		}
	}
	for _, r := range roots {
		walk(r, 0)
	}
	for i := range n {
		walk(i, 0)
	}
	return order, depth
}
