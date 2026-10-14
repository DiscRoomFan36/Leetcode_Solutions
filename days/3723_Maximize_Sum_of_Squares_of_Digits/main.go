package main

func maxSumOfSquares(num int, sum int) string {
    if sum > 9*num { return ""; }

    result := make([]byte, num);

    for i := range num {
        digit := min(9, sum);
        sum -= digit;
        result[i] = byte(digit + '0');
    }

    return string(result);
}
