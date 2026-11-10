package main

import "math"

func climbStairs(n int, costs []int) int {
    const INF = math.MaxInt;

    cost_to_reach := make([]int, n+1);
    for i := range cost_to_reach { cost_to_reach[i] = INF; }
    cost_to_reach[0] = 0;

    for i := range n {
        current_cost := cost_to_reach[i];

        for j := i+1; j <= i+3 && j < len(cost_to_reach); j += 1 {
            jump_cost := costs[j-1] + (j - i)*(j - i);
            cost_to_reach[j] = min(cost_to_reach[j], current_cost + jump_cost);
        }
    }

    return cost_to_reach[n];
}
