package main

func uniquePaths(grid [][]int) int {
    if len(grid) == 0 { return 0; }
    m, n := len(grid), len(grid[0]);

    type Cell struct {
        // number of entries coming from the left
        right int;
        // number of entries coming from the top
        down  int;
    }
    curr := make([]Cell, n);
    next := make([]Cell, n);
    curr[0].right = 1;

    const MOD = 1000000007;

    for j := range m {
        for i := range n {
            // reset the next
            next[i] = Cell{};

            if grid[j][i] == 1 {
                // we can only go certain direction

                // reflect right
                if i < n-1 { curr[i+1].right = curr[i].down; }
                // reflect down
                next[i].down = curr[i].right;

            } else {
                // else we can go anywere
                can_move := (curr[i].right + curr[i].down) % MOD;

                // go right
                if i < n-1 { curr[i+1].right = can_move; }
                // go down
                next[i].down = can_move;
            }

        }

        curr, next = next, curr;
    }

    return (curr[n-1].right + curr[n-1].down) % MOD;
}
