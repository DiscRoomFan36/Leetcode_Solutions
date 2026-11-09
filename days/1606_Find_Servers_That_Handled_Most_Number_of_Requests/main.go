package main

import (
	"fmt"
	"runtime"
)

func busiestServers(k int, arrival []int, load []int) []int {
    type Server struct {
        index               int;
        tasks_done          int;
        time_next_avalible  int;
    }

    waiting_to_be_free := Heap[Server, Empty_Struct]{ordering: Heap_Ordering_Min};
    waiting_to_be_free.compare_function = func(a, b *Server, _ *Empty_Struct) bool {
        return a.time_next_avalible < b.time_next_avalible;
    }

    compare_index := func(a, b *Server, _ *Empty_Struct) bool { return a.index < b.index; }

    before := Heap[Server, Empty_Struct]{ordering: Heap_Ordering_Min};
    before.compare_function = compare_index;

    after  := Heap[Server, Empty_Struct]{ordering: Heap_Ordering_Min};
    after.compare_function = compare_index;

    for i := range k { before.add(Server{i, 0, 0}); }

    for i := range arrival {
        arrival_time, load_time := arrival[i], load[i];

        first_server_id := i % k;
        if first_server_id == 0 {
            before, after = after, before;
            Assert(len(before.array) == 0);
        }

        for !waiting_to_be_free.is_empty() && waiting_to_be_free.peek().time_next_avalible <= arrival_time {
            server_freed := waiting_to_be_free.pop();
            // decide witch heap to add to
            if server_freed.index < first_server_id { before.add(server_freed);
            } else                                  { after .add(server_freed); }
        }

        var server_to_use Server;
        if        !after .is_empty() { server_to_use = after .pop();
        } else if !before.is_empty() { server_to_use = before.pop();
        } else                       { continue; } // no server avalible. request dropped

        server_to_use.tasks_done += 1;
        server_to_use.time_next_avalible = arrival_time + load_time;
        waiting_to_be_free.add(server_to_use);
    }

    best_jobs_handled   := 0;
    best_server_indexes := make([]int, 0);

    check_server := func(server Server) {
        if server.tasks_done > best_jobs_handled {
            // new best! clear rest.
            best_jobs_handled = server.tasks_done;
            best_server_indexes = best_server_indexes[:0];
        }

        if server.tasks_done == best_jobs_handled {
            Append(&best_server_indexes, server.index);
        }
    }

    for _, server := range waiting_to_be_free.array { check_server(server); }
    for _, server := range before            .array { check_server(server); }
    for _, server := range after             .array { check_server(server); }

    return best_server_indexes;
}



type Empty_Struct struct {};

type Heap_Ordering int;
const (
    // a min heap has the smallest value at the root,
    Heap_Ordering_Min Heap_Ordering = iota;
    // a max heap has the greatest value at the root,
    Heap_Ordering_Max;
)

type Heap[Item any, User_Data any] struct {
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
        panic("not supported");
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

