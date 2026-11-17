package main

func segmentCost(s string, l, m int) int {
    best := m;
    for d := 1; d <= m/2; d += 1 {
        if m % d != 0 { continue; }

        groups := m / d; // Each group contains groups characters
        changes := 0;
        for offset := 0; offset < d; offset += 1 {
            for t := 0; t < groups/2; t++ { // Pair characters from opposite ends of the group
                if s[l+offset+t*d] != s[l+offset+(groups-1-t)*d] {
                    changes += 1;
                }
            }
        }
        best = min(best, changes);
    }
return best;
}

func minimumChanges(s string, k int) int {
    n := len(s);
    cost := make([][]int, n);
    for l := range cost {
        cost[l] = make([]int, n);
    }
    for l := 0; l+1 < n; l++ {
        for r := l + 1; r < n; r++ { // Each substring must have length at least 2
            cost[l][r] = segmentCost(s, l, r-l+1);
        }
    }

    prev := make([]int, n);

    for start := 0; start < n; start++ { // The case seg = 1
        prev[start] = cost[start][n-1];
    }
    for seg := 2; seg <= k; seg++ { // Increase the number of segments from 2 to k
        curr := make([]int, n);
        for i := range curr { curr[i] = n; }
        limit := n - 1 - 2*(seg-1);
        for start := 0; start+2*seg <= n; start++ { // Leave at least 2*seg characters
            for e := start + 1; e <= limit; e++ {
                curr[start] = min(curr[start], cost[start][e]+prev[e+1]);
            }
        }
        prev, curr = curr, prev;
    }
    return prev[0];
}
