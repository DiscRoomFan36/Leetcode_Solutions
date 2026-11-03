package main

import "math"

func minMoves(nums []int) int {
    max_element := math.MinInt;
    for _, num := range nums {
        max_element = max(max_element, num);
    }

    total := 0;
    for _, num := range nums { total += max_element - num; }
    return total;
}
