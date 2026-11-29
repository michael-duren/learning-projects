package pathtree

import (
	"testing"
)

func TestBusiestFolder(t *testing.T) {
	tests := []struct {
		name  string
		paths []string
		want  [2]int
	}{
		{
			name:  "single file",
			paths: []string{`C:\folder1\file1.txt`},
			want:  [2]int{0, 1},
		},
		{
			name: "example 2: two drives",
			paths: []string{
				`C:\folder1\folder2\folder3\file1.txt`,
				`C:\folder1\folder2\folder4\file1.txt`,
				`D:\folder1\file1.txt`,
			},
			want: [2]int{3, 2},
		},
		{
			name: "example 3: repeated names",
			paths: []string{
				`C:\file\file\file\file\file.txt`,
				`C:\file\file\file\file2\file.txt`,
			},
			want: [2]int{4, 2},
		},
		{
			name: "same folder name on different drives is not merged",
			paths: []string{
				`C:\a\x.txt`,
				`D:\a\y.txt`,
				`E:\a\z.txt`,
			},
			want: [2]int{0, 1},
		},
		{
			name: "many files in one folder, deep chain elsewhere",
			paths: []string{
				`C:\flat\1.txt`,
				`C:\flat\2.txt`,
				`C:\flat\3.txt`,
				`C:\flat\4.txt`,
				`C:\deep\a\b\c\d\x.txt`,
			},
			want: [2]int{4, 4},
		},
		{
			name: "two top-level folders on one drive",
			paths: []string{
				`C:\a\b\1.txt`,
				`C:\a\c\2.txt`,
				`C:\z\3.txt`,
			},
			want: [2]int{2, 2},
		},
		{
			name: "shared prefix counted once",
			paths: []string{
				`C:\a\b\c\1.txt`,
				`C:\a\b\c\2.txt`,
				`C:\a\b\c\3.txt`,
			},
			want: [2]int{2, 3},
		},
		{
			name: "file sitting directly in a folder that also has subfolders",
			paths: []string{
				`C:\root\top.txt`,
				`C:\root\sub1\a.txt`,
				`C:\root\sub2\deeper\b.txt`,
			},
			want: [2]int{3, 3},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := busiestFolder(tc.paths)
			if got != tc.want {
				t.Errorf("\ninput:    %q\nexpected: %v\ngot:      %v", tc.paths, tc.want, got)
			}
		})
	}
}

// func TestBusiestFolderLarge(t *testing.T) {
// 	// 1000 files spread over C:\big\dir0..dir99, 10 files each.
// 	var paths []string
// 	for d := 0; d < 100; d++ {
// 		for f := 0; f < 10; f++ {
// 			paths = append(paths, fmt.Sprintf(`C:\big\dir%d\file%d.txt`, d, f))
// 		}
// 	}
// 	want := [2]int{100, 1000}
// 	if got := busiestFolder(paths); got != want {
// 		t.Errorf("large case: expected %v, got %v", want, got)
// 	}
// }
