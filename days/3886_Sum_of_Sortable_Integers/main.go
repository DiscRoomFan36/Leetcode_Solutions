package main

import "math"

func sortableIntegers(nums []int) int {
    n := len(nums);

    can_sort_with_k := func(k int) bool {
        if n % k != 0 { return false; }

        prev_largest := math.MinInt;

        // check if is sortable with cycles
        for i := range n / k {
            segment := nums[i * k : i * k + k];

            smallest := math.MaxInt;
            largest  := math.MinInt;
            largest_index := 0;
            for j := range k {
                num := segment[j];

                if largest < num {
                    largest = num;
                    largest_index = j;
                }
                smallest = min(smallest, num);
            }

            if smallest < prev_largest { return false; }
            prev_largest = largest;
            if largest == smallest { continue; }

            // move largest index forwards so the starting point for our
            // "check if the segment is sorted with rotation" is correct
            for {
                num_next := segment[(largest_index + 1) % k];

                if num_next == largest { largest_index += 1;
                } else                 { break; }
            }

            // check if the segment is sorted with rotation
            for j := range k-1 {
                num_curr := segment[(largest_index + 1 + j)     % k];
                num_next := segment[(largest_index + 1 + j + 1) % k];

                // aka cannot sort this segment
                //
                // aka the full list is not sorted.
                if !(num_curr <= num_next) { return false; }
            }
        }

        return true;
    }

    result := 0;
    for k := 1; k <= n; k += 1 {
        if can_sort_with_k(k) { result += k; }
    }
    return result;
}
