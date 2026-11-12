package main

func longestMonotonicSubarray(nums []int) int {
    best := 1;

    increaseing := 1;
    decreaseing := 1;
    for i := 1; i < len(nums); i += 1 {
        if nums[i-1] < nums[i] {
            increaseing += 1;
            best = max(best, increaseing);
        } else {
            increaseing = 1;
        }
        if nums[i-1] > nums[i] {
            decreaseing += 1;
            best = max(best, decreaseing);
        } else {
            decreaseing = 1;
        }
    }

    return best;
}
