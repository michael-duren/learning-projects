# Busiest Folder

**Difficulty:** Medium · **Time box:** 35 minutes · **No AI, no "suggest fix"**

## Problem

You are given a list of file paths on a Windows-style machine. Each path looks like:

```
<Drive>:\<folder1>\<folder2>\...\<folderN>\<fileName>
```

- `<Drive>` is a single uppercase letter (`C`, `D`, ...).
- Every path has **at least one folder** and **exactly one file** at the end.
- The drive root (for example `C:\`) is **not** a folder.
- Folder and file names are non-empty and contain letters, digits, `.` or `_`.
- The same file never appears twice, but different paths share folders.

For every folder, define:

- **subfolders**: the number of folders nested inside it at any depth (not counting itself).
- **files**: the number of files inside it at any depth.

Return two numbers: `[maxSubfolders, maxFiles]`, where `maxSubfolders` is the largest
subfolder count of any folder and `maxFiles` is the largest file count of any folder.
The two maximums can come from different folders.

```go
func busiestFolder(paths []string) [2]int
```

## Examples

**Example 1**

```
paths = ["C:\folder1\file1.txt"]
output = [0, 1]
```

`folder1` has no subfolders and one file.

**Example 2**

```
paths = [
  "C:\folder1\folder2\folder3\file1.txt",
  "C:\folder1\folder2\folder4\file1.txt",
  "D:\folder1\file1.txt",
]
output = [3, 2]
```

`C:\folder1` contains `folder2`, `folder3`, `folder4` (3 subfolders) and 2 files.
`D:\folder1` is a different folder from `C:\folder1`, because it is on another drive.

**Example 3**

```
paths = [
  "C:\file\file\file\file\file.txt",
  "C:\file\file\file\file2\file.txt",
]
output = [4, 2]
```

Names repeat, but each folder is identified by its full path. `C:\file` contains
4 subfolders: `file\file`, `file\file\file`, `file\file\file\file`, `file\file\file\file2`.

## Constraints

- `1 <= len(paths) <= 10^4`
- Each path has at most 100 components.

## Running the tests

```bash
cd pathtree
go test -v
```

Write your code in `solution.go`. Every test in `solution_test.go` should pass.

## When it breaks (the actual point of this rep)

1. Read the failing test's input, expected, and got.
2. Copy that one case into `main.go`-style scratch and print your tree after building it.
3. Trace the smallest failing input by hand on paper.
4. 15 minutes of that before looking anything up.
