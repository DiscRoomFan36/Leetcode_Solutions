package main

func nthUglyNumber(n int, a int, b int, c int) int {
    lcm_ab  := lcm(a, b);
    lcm_ac  := lcm(a, c);
    lcm_bc  := lcm(b, c);
    lcm_abc := lcm(lcm_ab, c);

    // im sure i will use the inclusion exclusion principle in my daily life.
    count_ugly := func(x int) int {
        return (x / a) + (x / b) + (x / c) - (x / lcm_ab) - (x / lcm_ac) - (x / lcm_bc) + (x / lcm_abc);
    }

    low, high := 1, 2_000_000_000; // 2*10^9
    for low < high {
        middle := (low + high) / 2;
        if count_ugly(middle) >= n {
            high = middle;
        } else {
            low = middle + 1;
        }
    }
    return low;
}

func lcm(a, b int) int {
    return a * b / gcd(a, b);
}

// https://en.wikipedia.org/wiki/Greatest_common_divisor#Binary_GCD_algorithm
func gcd(a, b int) int {
    if a == 0 { return b }
    if b == 0 { return a }

    // find shared powers of 2
    d := 0;
    for (a % 2 == 0) && (b % 2 == 0) {
        a /= 2;
        b /= 2;
        d += 1;
    }

    // make both odd
    for a % 2 == 0 { a /= 2; }
    for b % 2 == 0 { b /= 2; }

    // until a == b
    for a != b {
        if a < b { a, b = b, a; }

        a = (a - b) / 2;
        for a % 2 == 0 { a /= 2; }
    }

    return (1 << d) * a;
}
