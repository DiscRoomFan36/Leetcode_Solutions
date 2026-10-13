package main

import "slices"

func maxAlternatingSum(nums []int) int64 {
    for i := range nums {
        nums[i] *= nums[i];
    }

    slices.Sort(nums);

    answer := 0;
    for _, n := range nums[:len(nums)/2 ] { answer -= n; }
    for _, n := range nums[ len(nums)/2:] { answer += n; }
    return int64(answer);
}
