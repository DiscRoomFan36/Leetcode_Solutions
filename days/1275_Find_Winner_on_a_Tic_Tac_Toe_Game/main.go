package main

func tictactoe(moves [][]int) string {
    type Vec2 struct { x, y int; }

    board := [3][3]int{};

    // 0 == no one wins
    // else 1 == player 1
    // else 2 == player 2
    //
    // function could be better if we were given a position for something that changed.
    // however, this is tic tac toe.
    check_for_winner := func(board [3][3]int) int {
        winning_slots := [...][3]Vec2{
            // rows
            { {0, 0}, {0, 1}, {0, 2} },
            { {1, 0}, {1, 1}, {1, 2} },
            { {2, 0}, {2, 1}, {2, 2} },
            // cols
            { {0, 0}, {1, 0}, {2, 0} },
            { {0, 1}, {1, 1}, {2, 1} },
            { {0, 2}, {1, 2}, {2, 2} },
            // diags
            { {0, 0}, {1, 1}, {2, 2} },
            { {2, 0}, {1, 1}, {0, 2} },
        };

        for _, winning_line := range winning_slots {
            if len(winning_line) == 0 { panic("what"); }

            base_pos := winning_line[0];
            base := board[base_pos.y][base_pos.x];
            if base == 0 { continue; }

            is_all_the_same := true;
            for _, pos := range winning_line[1:] {
                if base != board[pos.y][pos.x] {
                    is_all_the_same = false;
                    break;
                }
            }
            if is_all_the_same { return base; }
        }

        return 0;
    }

    player_1s_turn := true;
    for _, move := range moves {
        y, x := move[0], move[1];

        if player_1s_turn { board[y][x] = 1;
        } else            { board[y][x] = 2; }

        player_1s_turn = !player_1s_turn;

        winner := check_for_winner(board);
        if winner == 1 { return "A"; }
        if winner == 2 { return "B"; }
    }

    if len(moves) == 3*3 { return "Draw"; }
    return "Pending";
}
