package main

func countServers(grid [][]int) int {
    m, n := len(grid), len(grid[0]);

    row_counts := make([]int, m);
    col_counts := make([]int, n);

    for j := range m {
        for i := range n {
            if grid[j][i] == 0 { continue; }

            row_counts[j] += 1;
            col_counts[i] += 1;
        }
    }

    result := 0;
    for j := range m {
        for i := range n {
            if grid[j][i] == 0 { continue; }

            if row_counts[j] > 1 || col_counts[i] > 1 {
                result += 1;
            }
        }
    }
    return result;
}
