package main

func countIslands(grid [][]int, k int) int {
    if len(grid) == 0 { return 0; }
    m, n := len(grid), len(grid[0]);

    type Vec2 struct { x, y int; };

    directions := [...]Vec2{
        { 1,  0},
        {-1,  0},
        { 0,  1},
        { 0, -1},
    };

    stack := make([]Vec2, 0);
    total_island_value := func(start_x, start_y int) int {
        total := 0;

        Append(&stack, Vec2{start_x, start_y});
        for len(stack) > 0 {
            pos := Pop(&stack);

            // check if we're not on land, and skip if true
            if grid[pos.y][pos.x] == 0 { continue; }

            // sum the land
            total += grid[pos.y][pos.x];
            grid[pos.y][pos.x] = 0;

            for _, dir := range directions {
                x, y := pos.x + dir.x, pos.y + dir.y;

                if !is_within(x, 0, n-1) { continue; }
                if !is_within(y, 0, m-1) { continue; }

                Append(&stack, Vec2{x, y});
            }
        }

        return total;
    }

    result := 0;
    for j := range m {
        for i := range n {
            if grid[j][i] == 0 { continue; }
            value := total_island_value(i, j);
            if value % k == 0 {
                result += 1;
            }
        }
    }
    return result;
}

func is_within(x, low, high int) bool {
    return low <= x && x <= high;
}

func Append[T any](slice *[]T, items ...T) *T {
    *slice = append(*slice, items...);
    return &(*slice)[len(*slice)-1];
}

func Pop[T any](slice *[]T) T {
    item  := (*slice)[ len(*slice)-1];
    *slice = (*slice)[:len(*slice)-1];
    return item;
}
