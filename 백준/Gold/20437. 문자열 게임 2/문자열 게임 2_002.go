package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var (
	r = bufio.NewReader(os.Stdin)
	w = bufio.NewWriter(os.Stdout)
)

func main() {
	defer w.Flush()

	line, _ := r.ReadString('\n')
	t, _ := strconv.Atoi(strings.TrimSpace(line))

	for range t {
		line, _ = r.ReadString('\n')
		s := strings.TrimSpace(line)

		line, _ = r.ReadString('\n')
		k, _ := strconv.Atoi(strings.TrimSpace(line))

		min3, max4 := stringGameV2(s, k)
		switch {
		case max4 == 0:
			fmt.Fprintln(w, -1)
		default:
			fmt.Fprintln(w, min3, max4)
		}
	}
}

func stringGameV2(s string, k int) (int, int) {
	if k == 1 {
		return 1, 1
	}

	var pos [26][]int
	min3, max4 := len(s), 0

	for i := range len(s) {
		c := s[i] - 'a'
		p := append(pos[c], i)
		pos[c] = p

		if len(p) >= k {
			dist := i - p[len(p)-k] + 1
			min3 = min(min3, dist)
			max4 = max(max4, dist)
		}
	}

	return min3, max4
}
