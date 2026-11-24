package main

func maxLength(nums []int) int {
    best_length := 1;
    for i := 0; i < len(nums); i += 1 {
        this_product := nums[i];
        this_gcd     := nums[i];
        this_lcm     := nums[i];

        for j := i+1; j < len(nums); j += 1 {
            num := nums[j];

            this_product *= num;
            this_gcd = gcd(this_gcd, num);
            this_lcm = this_lcm * num / gcd(this_lcm, num);

            if this_product == this_gcd * this_lcm {
                best_length = max(best_length, j - i + 1);
            }
        }
    }

    return best_length;
}



// https://en.wikipedia.org/wiki/Greatest_common_divisor#Binary_GCD_algorithm
func gcd(a, b int) int {
    if a <= 0 { return b }
    if b <= 0 { return a }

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
