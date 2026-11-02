package main

import "slices"

func minMoves2(nums []int) int {
    num_moves_to_all_equal := func(num int) int {
        total := 0;
        for _, n := range nums {
            total += Abs(num - n);
        }
        return total;
    }

    slices.Sort(nums);
    median := nums[len(nums)/2];

    return num_moves_to_all_equal(median);
}

func Abs(x int) int {
    if x < 0 { x *= -1; }
    return x;
}
