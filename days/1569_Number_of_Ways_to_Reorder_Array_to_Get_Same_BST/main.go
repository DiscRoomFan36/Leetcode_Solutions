package main

func numOfWays(nums []int) int {
    const MOD = 1_000_000_007;

    n := len(nums);

    tabel := make([][]int, n+1);
    for i := range n+1 {
        tabel[i] = make([]int, i+1);
        tabel[i][0] = 1;
        tabel[i][i] = 1;
        for j := 1; j < i; j += 1 {
            tabel[i][j] = (tabel[i-1][j-1] + tabel[i-1][j]) % MOD;
        }
    }

    var total_ways func(nums []int) int;
    total_ways = func(nums []int) int {
        if len(nums) < 3 { return 1; }

        root := nums[0];
        less_than    := make([]int, 0, len(nums)-1);
        greater_than := make([]int, 0, len(nums)-1);

        for _, n := range nums[1:] {
            if n < root {
                less_than    = append(less_than,    n);
            } else {
                greater_than = append(greater_than, n);
            }
        }

        number_of_rearranges := tabel[len(nums)-1][len(less_than)];
        left_ways  := total_ways(less_than)    % MOD;
        right_ways := total_ways(greater_than) % MOD;
        return (((left_ways * right_ways) % MOD) * number_of_rearranges) % MOD;
    }

    return (total_ways(nums) - 1) % MOD;
}
