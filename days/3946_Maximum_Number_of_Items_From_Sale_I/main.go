package main

import "math"

func maximumSaleItems(items [][]int, budget int) int {
    // factors and their counts
    all_factors := make(map[int]int);
    min_price := math.MaxInt;

    for _, item := range items {
        factor, price := item[0], item[1];
        all_factors[factor] += 1;
        min_price = min(min_price, price);
    }

    factor_to_items_that_divide := make(map[int]int);
    for factor, count := range all_factors {
        num_items := count;
        for other_factor, other_count := range all_factors {
            if factor == other_factor { continue; }
            if other_factor % factor != 0 { continue; }

            num_items += other_count;
        }
        factor_to_items_that_divide[factor] = num_items;
    }

    knapsack := make([]int, budget+1);
    for _, item := range items {
        factor, price := item[0], item[1];
        for j := budget; j >= price; j -= 1 {
            knapsack[j] = max(knapsack[j], knapsack[j-price] + factor_to_items_that_divide[factor]);
        }
    }

    answer := 0;
    for j := range budget+1 {
        answer = max(answer, knapsack[j] + (budget-j) / min_price);
    }
    return answer;
}
