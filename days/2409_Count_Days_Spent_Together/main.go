package main

import (
	"strconv"
	"strings"
)

func countDaysTogether(arriveAlice string, leaveAlice string, arriveBob string, leaveBob string) int {
    DAYS_IN_MONTHS := [...]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31};

    // index of day, and index of month
    string_to_day_and_month := func(input string) (int, int) {
        parts := strings.Split(input, "-");
        if len(parts) != 2 { panic("not the right format"); }

        month, err2 := strconv.Atoi(parts[0]);
        day  , err1 := strconv.Atoi(parts[1]);

        if err1 != nil || err2 != nil { panic("got error(s) when trying to parse a number"); }

        return day - 1, month - 1;
    }

    day_and_month_to_day_of_year := func(day int, month int) int {
        result := day;
        for i := range month { result += DAYS_IN_MONTHS[i]; }
        return result;
    }

    string_to_day_of_year := func(input string) int {
        day, month := string_to_day_and_month(input);
        return day_and_month_to_day_of_year(day, month);
    }

    alice_start := string_to_day_of_year(arriveAlice);
    alice_end   := string_to_day_of_year(leaveAlice);

    bob_start   := string_to_day_of_year(arriveBob);
    bob_end     := string_to_day_of_year(leaveBob);

    start := max(alice_start, bob_start);
    end   := min(alice_end,   bob_end);

    // fmt.Println("alice_start:", alice_start, "alice_end:", alice_end, "bob_start:", bob_start, "bob_end:", bob_end, "start:", start, "end:", end);

    // +1 makes the range incluseive.
    return max(end - start + 1, 0);
}
