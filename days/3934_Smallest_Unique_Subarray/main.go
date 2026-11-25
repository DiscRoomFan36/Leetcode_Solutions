package main

func smallestUniqueSubarray(nums []int) int {
    const MOD  = 1_000_000_007;
    const BASE = 100000;

    hashs  := make([]int, len(nums)+1);
    powers := make([]int, len(nums)+1);
    powers[0] = 1;

    for i, num := range nums {
        hashs [i+1] = (hashs [i]*BASE + num) % MOD;
        powers[i+1] = (powers[i]*BASE      ) % MOD;
    }

    is_unique_with_length := func(length int) bool {
        counts := make(map[int]int);

        for left := 0; left + length <= len(nums); left += 1 {
            right := left + length;

            key := (hashs[right] - hashs[left]*powers[length]%MOD + MOD) % MOD;
            counts[key] += 1;
        }

        for _, count := range counts {
            if count == 1 { return true; }
        }
        return false;
    }

    low, high := 1, len(nums);
    for low < high {
        // 64 bit integers for the win
        middle := (low + high) / 2;

        if is_unique_with_length(middle) {
            high = middle;
        } else {
            low = middle + 1;
        }
    }
    return low;
}
