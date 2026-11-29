package pathtree

import "strings"

type node struct {
	name     string
	file     bool
	children []*node
}

// busiestFolder returns [maxSubfolders, maxFiles] over every folder in paths.
// See README.md for the full problem.
func busiestFolderWithGraph(paths []string) [2]int {
	drives := map[string]*node{}

	for _, rawPath := range paths {
		path := strings.Split(rawPath, "\\")
		if len(path) < 2 {
			continue
		}
		var curr *node
		if v, exists := drives[path[0]]; exists {
			curr = v
		} else {
			curr = &node{name: path[0]}
			drives[path[0]] = curr
		}

		for i := 1; i < len(path); i++ {
			p := path[i]
			found := false
			for _, c := range curr.children {
				if c.name == p {
					curr = c
					found = true
				}
			}
			if found {
				continue
			}

			newNode := &node{name: p, file: i == len(path)-1}
			curr.children = append(curr.children, newNode)
			curr = newNode
		}
	}

	maxFolders, maxFiles := 0, 0
	var dfs func(n *node) (int, int)
	dfs = func(n *node) (int, int) {
		folders, files := 0, 0
		for _, c := range n.children {
			if c.file {
				files++
				continue
			}
			subF, subFiles := dfs(c)
			folders += 1 + subF
			files += subFiles
		}
		maxFolders = max(maxFolders, folders)
		maxFiles = max(maxFiles, files)
		return folders, files
	}

	for _, drive := range drives {
		for _, top := range drive.children {
			if !top.file {
				dfs(top)
			}
		}
	}

	return [2]int{maxFolders, maxFiles}
}
