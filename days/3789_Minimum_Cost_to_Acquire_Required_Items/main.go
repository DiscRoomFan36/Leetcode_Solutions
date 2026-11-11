package main

func minimumCost(cost1 int, cost2 int, costBoth int, need1 int, need2 int) int64 {
    return int64(minimumCost_int(cost1, cost2, costBoth, need1, need2));
}

func minimumCost_int(cost1 int, cost2 int, costBoth int, need1 int, need2 int) int {
    // a whole bunch of special cases
    {
        // one of the needs is zero
        if need1 == 0 || need2 == 0 { return min(costBoth, cost1) * need1 + min(costBoth, cost2) * need2; }

        // cost both is not worth it.
        if costBoth > cost1 + cost2 { return need1 * cost1 + need2 * cost2; }

        // cost both is better than buying either.
        if costBoth < cost1 && costBoth < cost2 { return costBoth * max(need1, need2); }

        // cost both is better than buying one of them
        if costBoth < cost1 { return costBoth * need1 + max(need2-need1, 0) * cost2; }
        if costBoth < cost2 { return costBoth * need2 + max(need1-need2, 0) * cost1; }
    }

    // best strategy is to buy costBoth until we only need to buy one at a time.
    return costBoth * min(need1, need2) + max(0, cost1 * (need1 - need2), cost2 * (need2 - need1));
}
