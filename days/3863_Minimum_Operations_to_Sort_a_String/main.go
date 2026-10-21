package main

import "slices"

func minOperations(s string) int {
    n := len(s);
    // its already sorted
    if n <= 1 { return 0; }

    bytes := []byte(s);

    sorted := make([]byte, n);
    copy(sorted, bytes);
    slices.Sort(sorted);

    // an obvious base case
    is_already_sorted := true;
    for i := range n {
        if bytes[i] != sorted[i] {
            is_already_sorted = false;
            break;
        }
    }
    if is_already_sorted { return 0; }

    // cannot sort this.
    if n == 2 { return -1; }

    // if one of the ends is good, we only need one sort for this
    if bytes[  0] == sorted[  0] { return 1; }
    if bytes[n-1] == sorted[n-1] { return 1; }

    // there is only one case where this function can return 3, example:
    //   "z____a"
    // HOWEVER, this is only 3 when there are no a's or z's anywhere else in the string.
    for _, c := range bytes[1:n-1] {
        if c == sorted[0] || c == sorted[n-1] {
            return 2;
        }
    }

    return 3;
}
