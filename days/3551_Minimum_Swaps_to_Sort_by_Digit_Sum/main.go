package main

import (
	"cmp"
	"slices"
)

func minSwaps(nums []int) int {
    sorted := make([]int, len(nums));
    copy(sorted, nums);

    slices.SortFunc(sorted,
        func(a, b int) int {
            digit_sum_a := digit_sum(a);
            digit_sum_b := digit_sum(b);

            if digit_sum_a != digit_sum_b {
                return cmp.Compare(digit_sum_a, digit_sum_b);
            }
            return cmp.Compare(a, b);
        },
    );


    // now figure out minimal swaps
    num_to_position := make(map[int]int);
    for i, n := range sorted { num_to_position[n] = i; }

    visited := make([]bool, len(nums));

    cycles := 0;
    for i := range nums {
        if visited[i] { continue; }

        cycles += 1;

        j := i;
        for !visited[j] {
            visited[j] = true;

            j = num_to_position[nums[j]];
        }
    }
    return len(nums) - cycles;
}

func digit_sum(x int) int {
    sum := 0;
    for x > 0 {
        sum += x % 10;
        x /= 10;
    }
    return sum;
}
