package main

func checkString(s string) bool {
    seen_b := false;
    for _, c := range s {
        if c == 'b' { seen_b = true; }
        if c == 'a' {
            if seen_b { return false; }
        }
    }
    return true;
}
