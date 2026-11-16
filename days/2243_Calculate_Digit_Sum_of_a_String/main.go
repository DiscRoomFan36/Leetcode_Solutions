package main

import "strings"

func digitSum(s string, k int) string {
    curr := make([]int, 0);
    next := make([]int, 0);

    // initalize curr
    for _, c := range s { Append(&curr, int(c - '0')); }

    for len(curr) > k {
        next = next[:0]; // clear next

        for i := 0; i < len(curr); i += k {
            sum := 0;
            for j := range k {
                index := i + j;
                if index >= len(curr) { break; }

                sum += curr[index];
            }

            // special case, this is what the question asks for
            if sum == 0 {
                Append(&next, 0);
                continue;
            }

            digits := make([]int, 0);
            for sum > 0 {
                Append(&digits, sum % 10);
                sum /= 10;
            }

            // digits are in reverse order
            for j := len(digits)-1; j >= 0; j -= 1 { Append(&next, digits[j]); }
        }

        curr, next = next, curr;
    }

    sb := strings.Builder{};
    for _, num := range curr { sb.WriteRune(rune(num + '0')); }
    return sb.String();
}

func Append[T any](slice *[]T, items ...T) *T {
    *slice = append(*slice, items...);
    return &(*slice)[len(*slice)-1];
}
