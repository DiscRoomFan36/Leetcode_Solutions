package main

import "math"

func minimumSumSubarray(nums []int, l int, r int) int {
    const INF = math.MaxInt;
    best_sum := INF;

    for length := l; length <= r; length += 1 {
        sum := 0;
        for index := range length { sum += nums[index]; }

        if sum > 0 { best_sum = min(best_sum, sum); }

        // sliding window
        for index := length; index < len(nums); index += 1 {
            sum -= nums[index - length];
            sum += nums[index];
            if sum > 0 { best_sum = min(best_sum, sum); }
        }

        // 1 is best possible score.
        if best_sum == 1 { break; }
    }

    if best_sum == INF { return -1; }
    return best_sum;
}
