package main

import (
	"cmp"
	"math"
	"slices"
)

func maximumSaleItems(_items [][]int, budget int) int {
    type Item struct {
        factor int;
        price int;
    }

    items := make([]Item, len(_items));
    for i, item := range _items {
        factor, price := item[0], item[1];
        items[i] = Item{ factor, price, };
    }

    slices.SortFunc(items, func(a, b Item) int { return cmp.Compare(a.price, b.price); });

    max_factor := math.MinInt;
    for _, item := range items {
        max_factor = max(max_factor, item.factor);
    }

    // factors and their counts
    all_factors := make([]int, max_factor+1);
    for _, item := range items {
        all_factors[item.factor] += 1;
    }

    for i := 1; i <= max_factor; i += 1 {
        if all_factors[i] <= 0 { continue; }

        for j := i * 2; j <= max_factor; j += i {
            all_factors[i] += all_factors[j];
        }
    }

    min_price := items[0].price;

    answer := 0;
    for _, item := range items {
        if item.price > min_price*2 { break; }

        count := all_factors[item.factor] - 1;
        to_take := min(count, budget / item.price);
        answer += to_take * 2;
        budget -= to_take * item.price;
    }
    answer += budget / min_price;
    return answer;
}
