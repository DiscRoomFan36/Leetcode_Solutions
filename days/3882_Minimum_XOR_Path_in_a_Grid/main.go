package main

func minCost(grid [][]int) int {
    if len(grid) == 0 { return 0; }
    m, n := len(grid), len(grid[0]);

    type Cell struct {
        state [1024]bool;
    };

    prev := make([]Cell, n);
    curr := make([]Cell, n);

    // the inital state, we are at (0, -1), XOR == 0
    curr[0].state[0] = true;

    for j := range m {
        curr, prev = prev, curr;

        for i := range n {
            // clear the cell
            curr[i] = Cell{};

            num := grid[j][i];
            for k, b := range prev[i].state {
                if !b { continue; }
                curr[i].state[num ^ k] = true;
            }

            if i > 0 {
                for k, b := range curr[i-1].state {
                    if !b { continue; }
                    curr[i].state[num ^ k] = true;
                }
            }
        }
    }

    for i, b := range curr[n-1].state {
        if b { return i; }
    }
    panic("unreachable");
}
