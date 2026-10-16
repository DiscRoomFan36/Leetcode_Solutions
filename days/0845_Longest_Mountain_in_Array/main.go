package main

func longestMountain(arr []int) int {
    best_mountain := 0;

    for peak := 1; peak < len(arr)-1; peak += 1 {
        if !(arr[peak-1] < arr[peak] && arr[peak] > arr[peak+1]) { continue; }

        start := peak-1;
        for ; start > 0; start -= 1 {
            if arr[start-1] >= arr[start] { break; }
        }

        end := peak+1;
        for ; end < len(arr)-1; end += 1 {
            if arr[end+1] >= arr[end] { break; }
        }

        length := end - start + 1;
        best_mountain = max(best_mountain, length);

        peak = end;
    }

    return best_mountain;
}
