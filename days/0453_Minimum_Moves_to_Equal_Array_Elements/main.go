package main

import "math"

func minMoves(nums []int) int {
    min_element := math.MaxInt;
    for _, num := range nums {
        min_element = min(min_element, num);
    }

    total := 0;
    for _, num := range nums {
        total += num - min_element;
    }
    return total;
}
