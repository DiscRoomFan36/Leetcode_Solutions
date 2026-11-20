package main

import "slices"

func maxSelectedElements(nums []int) int {
    slices.Sort(nums);

    if len(nums) <= 1 { return len(nums); }

    // assume we start at index i, how long a sequence can we make?
    best_length := 1;
    for i := 0; i < len(nums); i += 1 {
        // we are not changeing nums[i]

        // look backwards
        length_backwards := 0;
        number_backwards := nums[i];
        for j := i-1; j >= 0; j -= 1 {
            // direct sequence or
            // need to add 1, but its fine
            if nums[j] == number_backwards-2 || nums[j] == number_backwards-1 {
                length_backwards += 1;
                number_backwards -= 1;

            } else {
                // if we are in a run of the same character, its fine, dont exit yet
                if nums[j] >= number_backwards { continue; }

                // else we can't continue.
                break;
            }
        }

        // look forwards
        length_forwards := 0;
        number_forwards := nums[i];
        for j := i+1; j < len(nums); j += 1 {
            // direct sequence or
            // need to add 1, but its fine
            if nums[j] == number_forwards || nums[j] == number_forwards+1 {
                length_forwards += 1;
                number_forwards += 1;

            } else {
                // if we are in a run of the same character, its fine, dont exit yet
                if nums[j] <= number_forwards { continue; }

                // else we can't continue.
                break;
            }
        }

        best_length = max(best_length, 1 + length_backwards + length_forwards);
        i += length_forwards;
    }
    return best_length;
}
