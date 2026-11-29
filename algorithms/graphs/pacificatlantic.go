package graphs

import "container/list"

func pacificAtlantic(heights [][]int) [][]int {
	ROWS, COLS := len(heights), len(heights[0])
	DIRS := [4][2]int{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}
	pac, atl := [][2]int{}, [][2]int{}
	pacValid, atlValid := make([][]bool, ROWS), make([][]bool, ROWS)

	bfs := func(starting [][2]int, valid [][]bool) {
		q := list.New()
		for _, s := range starting {
			q.PushBack(s)
		}

		for q.Len() > 0 {
			el := q.Front()
			q.Remove(el)
			arr := el.Value.([2]int)
			r, c := arr[0], arr[1]
			for _, dir := range DIRS {
				nr, nc := r+dir[0], c+dir[1]
				if min(nr, nc) < 0 || nr >= ROWS || nc >= COLS || valid[nr][nc] || heights[nr][nc] < heights[r][c] {
					continue
				}
				valid[nr][nc] = true
				q.PushBack([2]int{nr, nc})
			}
		}
	}

	for row := range ROWS {
		// init
		pacValid[row] = make([]bool, COLS)
		atlValid[row] = make([]bool, COLS)
		// mark
		pac = append(pac, [2]int{row, 0})
		pacValid[row][0] = true
		atl = append(atl, [2]int{row, COLS - 1})
		atlValid[row][COLS-1] = true
	}
	for col := range COLS {
		if !pacValid[0][col] {
			pac = append(pac, [2]int{0, col})
			pacValid[0][col] = true
		}
		if !atlValid[ROWS-1][col] {
			atl = append(atl, [2]int{ROWS - 1, col})
			atlValid[ROWS-1][col] = true
		}
	}

	bfs(pac, pacValid)
	bfs(atl, atlValid)

	rv := [][]int{}
	for row := range ROWS {
		for col := range COLS {
			if pacValid[row][col] && atlValid[row][col] {
				rv = append(rv, []int{row, col})
			}
		}
	}

	return rv
}
