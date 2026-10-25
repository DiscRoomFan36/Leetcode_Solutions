package main

func closedIsland(grid [][]int) int {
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

    use_stack_to_turn_land_to_water := func() {
        for len(stack) > 0 {
            pos := Pop(&stack);

            // check if we're not on land, and skip if true
            if grid[pos.y][pos.x] != 0 { continue; }
            grid[pos.y][pos.x] = 1;

            for _, dir := range directions {
                x, y := pos.x + dir.x, pos.y + dir.y;

                if !is_within(x, 0, n-1) { continue; }
                if !is_within(y, 0, m-1) { continue; }

                Append(&stack, Vec2{x, y});
            }
        }
    }

    // first remove all islands that touch the edge, turn them to water

    // add all edges to the stack
    for i := range n { Append(&stack, Vec2{i, 0}, Vec2{i, m-1}); }
    for i := range m { Append(&stack, Vec2{0, i}, Vec2{n-1, i}); }
    use_stack_to_turn_land_to_water();

    result := 0;
    for j := range m {
        for i := range n {
            if grid[j][i] != 0 { continue; }

            // any new land we see must be surrounded
            result += 1;

            // turn this land into water
            Append(&stack, Vec2{i, j});
            use_stack_to_turn_land_to_water();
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
