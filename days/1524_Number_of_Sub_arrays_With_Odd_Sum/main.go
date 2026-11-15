package main

func numOfSubarrays(arr []int) int {
    const MOD = 1_000_000_007;

    result     := 0;
    prefix_sum := 0;
    // number of times the prefix_sum was odd or even
    odd_count  := 0;
    even_count := 1;

    for _, num := range arr {
        prefix_sum += num;

        if prefix_sum % 2 == 0 {
            result += odd_count;
            even_count += 1;
        } else {
            result += even_count;
            odd_count  += 1;
        }
        result %= MOD;
    }
    return result;
}
