package main

import "slices"

func minimizeSum(nums []int) int {
    if len(nums) <= 2 { return 0; }

    slices.Sort(nums);

    return min(
        // change the first and last
        nums[len(nums)-2] - nums[1],
        // change 2 first
        nums[len(nums)-1] - nums[2],
        // change 2 last
        nums[len(nums)-3] - nums[0],
    );
}
