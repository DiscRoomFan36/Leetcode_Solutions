package main

func canAliceWin(n int) bool {
    alice_win := false;
    num_to_remove := 10;
    for num_to_remove > 0 {
        if n < num_to_remove {
            return alice_win;
        }

        n -= num_to_remove;
        num_to_remove -= 1;
        alice_win = !alice_win;
    }

    // shouldnt reach here,
    return alice_win;
}
