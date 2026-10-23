package main

func sortPermutation(nums []int) int {
    // some large number with all 1's bits
    bits := ^0;

    for i, num := range nums {
        if num != i {
            // we cannot have any 1's bits in positions that this number dose not have,
            // if we did, we could never swap this number to its correct position.
            bits &= i;
            // we will also be needing to swap this one as well, why not now?
            bits &= num;
        }

        // zero is the terminator, we cannot make any swaps
        if bits == 0 { break; }
    }

    // check if it was sorted
    if bits == ^0 { return 0; }

    // else this is the maximum k
    return bits;
}
