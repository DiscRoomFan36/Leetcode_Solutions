package main

func createGrid(m int, n int) []string {
    only_one_open := ".";
    all_open      := ".";
    for range n-1 {
        only_one_open = only_one_open + "#";
        all_open      = all_open      + ".";
    }

    result := make([]string, 0, m);
    for range m-1 {
        result = append(result, only_one_open);
    }
    result = append(result, all_open);

    return result;
}
