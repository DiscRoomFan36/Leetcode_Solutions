package main

import "slices"

func targetIndices(nums []int, target int) []int {
    slices.Sort(nums);

    result := make([]int, 0);

    index, _ := slices.BinarySearch(nums, target);
    for index > 0 && nums[index-1] == target { index -= 1; }

    for ; index < len(nums) && nums[index] == target; index += 1 {
        result = append(result, index);
    }
    return result;
}
