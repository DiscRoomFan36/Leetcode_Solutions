package main

import (
	"cmp"
	"fmt"
	"math"
	"runtime"
)

func minOperations(nums []int, x int, k int) int64 {
    type Size_And_Sum struct {
        size int;
        sum  int;
    }

    left  := Heap[int, Size_And_Sum]{ordering: Heap_Ordering_Max};
    right := Heap[int, Size_And_Sum]{ordering: Heap_Ordering_Min};
    // a method to delay deletion from the heaps.
    delayed := make(map[int]int);

    // operations_to_equal[i] = min_operations_to_make_equal(nums[i:i+x]);
    operations_to_equal := make([]int, len(nums));

    prune := func(heap *Heap[int, Size_And_Sum]) {
        for !heap.is_empty() && delayed[heap.peek()] > 0 {
            delayed[heap.pop()] -= 1;
        }
    }

    balance := func() {
        if left.user_data.size > right.user_data.size + 1 {
            num := left.pop();
            right.add(num);
            right.user_data.sum  += num;
            left .user_data.sum  -= num;
            right.user_data.size += 1;
            left .user_data.size -= 1;
            prune(&left);
        } else if right.user_data.size > left.user_data.size {
            num := right.pop();
            left.add(num);
            left .user_data.sum  += num;
            right.user_data.sum  -= num;
            left .user_data.size += 1;
            right.user_data.size -= 1;
            prune(&right);
        }
    }

    for i, num := range nums {
        if left.is_empty() || num <= left.peek() {
            left.add(num);
            left.user_data.size += 1;
            left.user_data.sum  += num;
        } else {
            right.add(num);
            right.user_data.size += 1;
            right.user_data.sum  += num;
        }

        balance();

        if i >= x {
            num := nums[i-x];
            delayed[num] += 1;
            if num <= left.peek() {
                left.user_data.size -= 1;
                left.user_data.sum  -= num;
                if num == left.peek() { prune(&left); }
            } else {
                right.user_data.size -= 1;
                right.user_data.sum  -= num;
                if num == right.peek() { prune(&right); }
            }

            balance();
        }
        if i >= x-1 {
            median := left.peek();
            operations_to_equal[i] = right.user_data.sum - left.user_data.sum + median * (left.user_data.size - right.user_data.size);
        }
    }

    // dynamic programing portion of the question
    dp := make_grid[int](k+1, len(nums));
    // set everything to inf, execpt dp[i][0];
    for i := range dp {
        for j := 1; j <= k; j += 1 {
            dp[i][j] = math.MaxInt;
        }
    }

    for j := 1; j <= k; j += 1 {
        if j == 1 {
            dp[x - 1][j] = operations_to_equal[x - 1];
        } else {
            dp[j*x - 1][j] = dp[(j-1)*x - 1][j-1] + operations_to_equal[j*x - 1];
            // dp[j*x-1][j] = dp[(j-1)*x-1][j-1] + operations_to_equal[j*x-1];
        }
    }
    for j := 1; j <= k; j += 1 {
        for i := j*x; i < len(nums); i += 1 {
            dp[i][j] = min(dp[i-x][j-1] + operations_to_equal[i], dp[i-1][j]);
        }
    }
    return int64(dp[len(nums)-1][k]);
}


type Heap_Ordering int;
const (
    // a min heap has the smallest value at the root,
    Heap_Ordering_Min Heap_Ordering = iota;
    // a max heap has the greatest value at the root,
    Heap_Ordering_Max;
)

type Empty_Struct struct {};

type Heap[Item cmp.Ordered, User_Data any] struct {
    ordering Heap_Ordering;

    array []Item;

    user_data User_Data;

    // a function that returns true if a < b, if left nil, uses heap_default_compare_function(), witch assumes the type of item is numeric
    //
    // input is pointers to 2 elements in the array
    compare_function func(a, b *Item, user_data *User_Data) bool;
}

func (heap *Heap[Item, User_Data]) add(item_to_add Item) {
    Append(&heap.array, item_to_add);

    // sift the added element up until the heap is restored
    heap.sift_up(len(heap.array) - 1);
}

func (heap *Heap[Item, User_Data]) pop() Item {
    result, ok := heap.pop_safe();
    Assert(ok);
    return result;
}
func (heap *Heap[Item, User_Data]) pop_safe() (Item, bool) {
    if len(heap.array) == 0 {
        var default_value Item;
        return default_value, false;
    }

    Swap_Array(heap.array[:], 0, len(heap.array)-1);
    smallest_element := Pop(&heap.array);

    heap.sift_down(0);
    return smallest_element, true;
}

// returns the minimum (or the maximum) value of the heap
//
// will panic on empty heap
func (heap *Heap[Item, User_Data]) peek() Item {
    result, ok := heap.peek_safe();
    Assert(ok);
    return result;
}
func (heap *Heap[Item, User_Data]) peek_safe() (Item, bool) {
    if len(heap.array) == 0 {
        var default_value Item;
        return default_value, false;
    }
    return heap.array[0], true;
}

func (heap *Heap[Item, User_Data]) is_empty() bool { return len(heap.array) == 0; }

func heap_index_to_connections(index int) (parent int, left_child int, right_child int) {
    return (index - 1) / 2, index*2 + 1, index*2 + 2;
}

// uses the ordering of the heap to determine witch should go towards the root
//
// return true if thing at index 'i' wants to go towards the root.
func (heap *Heap[Item, User_Data]) compare_wants_to_go_to_root(i int, j int) bool {
    i_value := &heap.array[i];
    j_value := &heap.array[j];

    var compare_result bool;
    if heap.compare_function != nil {
        compare_result = heap.compare_function(i_value, j_value, &heap.user_data);
    } else {

        compare_result = cmp.Compare(*i_value, *j_value) <= 0;
        // compare_result = cmp.Compare(*i_value < *j_value;

        // panic("not supported");
    }

    if heap.ordering == Heap_Ordering_Min {
        return compare_result;
    } else if heap.ordering == Heap_Ordering_Max {
        return !compare_result;
    } else {
        panic("unknown ordering");
    }
}

func (heap *Heap[Item, User_Data]) sift_up(index int) {
    for index != 0 {
        parent, _, _ := heap_index_to_connections(index);

        // stopping condition
        if !heap.compare_wants_to_go_to_root(index, parent) { break; }

        // else bubble up.
        Swap_Array(heap.array[:], index, parent);
        // recur
        index = parent;
    }
}

func (heap *Heap[Item, User_Data]) sift_down(index int) {
    for {
        _, left_index, right_index := heap_index_to_connections(index);

        // the index that wants to go to the root.
        smallest_index := index;

        if left_index < len(heap.array) {
            if heap.compare_wants_to_go_to_root(left_index, smallest_index) {
                smallest_index = left_index;
            }
        }

        // right cannot be valid if left is not valid, but im just kinda
        // hoping the computer turns this entire thing into a conditional move.
        if right_index < len(heap.array) {
            if heap.compare_wants_to_go_to_root(right_index, smallest_index) {
                smallest_index = right_index;
            }
        }

        // stopping condition, thing at index is already the biggest thing
        if smallest_index == index { break; }

        // bubble down
        Swap_Array(heap.array[:], index, smallest_index);
        // recur
        index = smallest_index;
    }
}

// sometimes your variable names are long
func Swap[T any](a, b *T) {
    if a == b { return; }
    *a, *b = *b, *a;
}

func Swap_Array[T any](array []T, i, j int) {
    if i == j { return; }
    Swap(&array[i], &array[j]);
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

func Assert(ok bool) {
    if ok { return; }
    // TODO give caller information with
    _, file, line, caller_ok := runtime.Caller(1);
    if !caller_ok { fmt.Printf("WARNING: runtime could not caller info.\n"); }
    panic(fmt.Sprintf("triggered an assert! at [%s:%d]", file, line));
}

// makes a grid, with default values. i hope go can turn this into something cool.
//
// might be better to make([]T, m*n) then grab some slices.
func make_grid[T any](n, m int) [][]T {
    grid := make([][]T, m);
    for j := range m { grid[j] = make([]T, n); }
    return grid;
}
