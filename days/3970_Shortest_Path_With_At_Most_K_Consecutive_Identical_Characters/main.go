package main

import (
	"fmt"
	"runtime"
)

func shortestPath(n int, edges [][]int, labels string, k int) int {
    type Path struct {
        to     int;
        weight int;
    }
    type Cell struct {
        edges []Path;
        label byte;
    }
    nodes := make([]Cell, n);
    for i := range len(labels) { nodes[i].label = labels[i]; }
    
    for _, edge := range edges {
        u, v, w := edge[0], edge[1], edge[2];

        Append(&nodes[u].edges, Path{v, w});
    }

    type State_Without_Weight struct {
        current_node int;
        last_character byte;
        num_consecutive int16;
    }

    type State struct {
        State_Without_Weight;

        current_weight int;
    }

    inital_state := State{
        State_Without_Weight: State_Without_Weight{
            current_node:    0,
            last_character:  nodes[0].label,
            num_consecutive: 1,
        },
        current_weight: 0,
    };

    type Empty_Struct struct{};

    var heap Heap[State, Empty_Struct];
    heap.ordering = Heap_Ordering_Min;
    heap.compare_function = func(a, b *State, _ *Empty_Struct) bool {
        return a.current_weight < b.current_weight;
    }

    heap.add(inital_state);

    state_without_weight_to_weight := make(map[State_Without_Weight]int);

    for !heap.is_empty() {
        state := heap.pop();

        if state.current_node == n-1 {
            // because of the heap, this is the minimum weight
            return state.current_weight;
        }

        // casheing
        best_weight, found := state_without_weight_to_weight[state.State_Without_Weight];
        if found && best_weight <= state.current_weight { continue; }
        state_without_weight_to_weight[state.State_Without_Weight] = state.current_weight;

        for _, path := range nodes[state.current_node].edges {
            path_to_node_info := &nodes[path.to];

            next_state := state;
            next_state.current_node = path.to;
            next_state.current_weight += path.weight;

            if state.last_character == path_to_node_info.label {
                next_state.num_consecutive += 1;
                // invalid path!
                if next_state.num_consecutive > int16(k) { continue; }
            } else {
                next_state.last_character = path_to_node_info.label;
                next_state.num_consecutive = 1;
            }

            heap.add(next_state);
        }
    }

    // no path found
    return -1;
}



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
