package pathtree

import "strings"

type inode struct {
	children map[string]inode
	isfile   bool
}

func busiestFolder(paths []string) [2]int {
	drives := map[string]inode{}
	for _, rawPath := range paths {
		path := strings.Split(rawPath, "\\")
		if len(path) < 2 {
			continue
		}

		var curr inode
		if p, exists := drives[path[0]]; exists {
			curr = p
		} else {
			curr = inode{children: map[string]inode{}}
			drives[path[0]] = curr
		}

		for i := 1; i < len(path); i++ {
			if p, exists := curr.children[path[i]]; exists {
				curr = p
				continue
			}
			newCurr := inode{children: map[string]inode{}}

			if i == len(path)-1 {
				newCurr.isfile = true
			}
			curr.children[path[i]] = newCurr
			curr = newCurr
		}
	}

	subFolders, subFiles := 0, 0
	var dfs func(node inode) (int, int)
	dfs = func(node inode) (int, int) {
		if node.isfile {
			return 1, 0
		}
		files, folders := 0, 0
		for _, nn := range node.children {
			f, fo := dfs(nn)
			files += f
			if !nn.isfile {
				folders += fo + 1
			}
		}
		subFiles = max(subFiles, files)
		subFolders = max(subFolders, folders)
		return files, folders
	}

	for _, node := range drives {
		for _, folder := range node.children {
			dfs(folder)
		}
	}

	return [2]int{subFolders, subFiles}
}
