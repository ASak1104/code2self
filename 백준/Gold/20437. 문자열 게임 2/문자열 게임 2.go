package main

import (
	"bufio"
	"fmt"
	"maps"
	"math"
	"os"
	"strconv"
	"strings"
)

var (
	r    = bufio.NewReader(os.Stdin)
	w    = bufio.NewWriter(os.Stdout)
	line string
)

func main() {
	defer func() {
		_ = w.Flush()
	}()

	line, _ = r.ReadString('\n')
	t, _ := strconv.Atoi(strings.TrimSpace(line))
	for range t {
		line, _ = r.ReadString('\n')
		s := strings.TrimSpace(line)
		line, _ = r.ReadString('\n')
		k, _ := strconv.Atoi(strings.TrimSpace(line))
		_, _ = stringGameV2(s, k)
	}
}

func stringGameV2(s string, k int) (int, error) {
	cmap := make(map[int32][]int, len(s))
	cmax := math.MinInt
	for i, c := range s {
		if cmap[c] == nil {
			cmap[c] = make([]int, 0, len(s))
		}
		cmap[c] = append(cmap[c], i)
		cmax = max(cmax, len(cmap[c]))
	}

	if cmax < k {
		return fmt.Fprintln(w, "-1")
	}

	min3, max4 := math.MaxInt, math.MinInt
	for indices := range maps.Values(cmap) {
		ans3, ans4 := answer(indices, k)
		if ans3 < 0 || ans4 < 0 {
			continue
		}
		min3, max4 = min(min3, ans3), max(max4, ans4)
	}

	return fmt.Fprintf(w, "%d %d\n", min3, max4)
}

func answer(indices []int, k int) (int, int) {
	start, end := indices[0], indices[len(indices)-1]
	switch {
	case len(indices) < k:
		return -1, -1
	case len(indices) == k:
		return end - start + 1, end - start + 1
	}

	ans3, ans4 := math.MaxInt, math.MinInt
	left, right := 0, k-1
	for right < len(indices) {
		dist := indices[right] - indices[left] + 1
		ans3, ans4 = min(ans3, dist), max(ans4, dist)
		left, right = left+1, right+1
	}

	return ans3, ans4
}
