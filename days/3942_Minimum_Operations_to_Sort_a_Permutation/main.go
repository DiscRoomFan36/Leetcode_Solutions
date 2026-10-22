package main

func minOperations(nums []int) int {
    n := len(nums);

    if n == 1 { return 0; }
    if n == 2 {
        if nums[0] < nums[1] { return 0; }
        return 1;
    }

    start := 0;
    for nums[start] != 0 { start += 1; }

    ascending  := true;
    descending := true;
    for i := 1; i < n; i += 1 {
        value := nums[(i + start) % n];

        if value != i   { ascending  = false; }
        if value != n-i { descending = false; }

        if !ascending && !descending { return -1; }
    }

    if ascending {
        return min(start, n - start + 2);
    } else {
        return min(n - start, 2 + start);
    }
}

func Proper_Mod(x, y int) int {
    return ((x % y) + y) % y;
}
