package main

func sumCounts(nums []int) int {
    result := 0;

    for i := 0; i < len(nums); i += 1 {
        num_to_counts := make(map[int]int);
        for j := i; j < len(nums); j += 1 {
            num_to_counts[nums[j]] += 1;
            result += len(num_to_counts) * len(num_to_counts);
        }
    }

    return result;
}
