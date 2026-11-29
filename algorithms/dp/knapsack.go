package dp

func DP(profit, weight []int, capacity int) int {
	n, m := len(profit), capacity

	// initialize DP array
	dp := make([][]int, n)
	for i := range n {
		dp[i] = make([]int, m+1)
		dp[i][0] = 0
		for c := range m + 1 {
			if weight[0] <= c {
				dp[0][c] = profit[0]
			}
		}
	}

	for i := 1; i < n; i++ {
		for c := 1; c < m+1; c++ {
			skipped := dp[i][c-1]
			include := 0
			if c-weight[i] >= 0 {
				include = profit[i] + dp[i-1][c-weight[i]]
			}
			dp[i][c] = max(include, skipped)
		}
	}

	return dp[n-1][m]
}
