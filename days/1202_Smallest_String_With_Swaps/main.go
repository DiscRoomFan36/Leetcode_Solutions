package main

import (
	"slices"
	"strings"
)

func smallestStringWithSwaps(s string, pairs [][]int) string {
    const NO_GROUP = -1;
    number_to_group := make([]int, len(s));
    for i := range number_to_group { number_to_group[i] = NO_GROUP; }

    type Group struct {
        active_group     bool;
        numbers_in_group []int;

        // after we connect the pairs, use these
        byte_array []byte;
        byte_array_index int;
    }
    groups := make([]Group, 0);

    get_group := func(index int) *Group {
        group_index := number_to_group[index];
        if group_index == NO_GROUP { return nil; }
        return &groups[group_index];
    }

    connect_pair := func(u, v int) {
        if u == v { return; }
        group_u, group_v := get_group(u), get_group(v);

        switch true {
            case (group_u == nil) && (group_v == nil): {
                // both are not apart of a group

                // make friends
                group_index := len(groups);
                new_group := Append(&groups, Group{});

                new_group.active_group = true;
                Append(&new_group.numbers_in_group, v, u);

                number_to_group[u] = group_index;
                number_to_group[v] = group_index;
            }
            case (group_u != nil) && (group_v != nil): {
                // both are in a group

                // already friends check
                if group_u == group_v { return; }

                // join groups

                // make u the bigger number of people in group
                if len(group_u.numbers_in_group) < len(group_v.numbers_in_group) {
                    Swap(&u, &v);
                    Swap(&group_u, &group_v);
                }


                // gross inner map thing
                for _, index := range group_v.numbers_in_group {
                    number_to_group[index] = number_to_group[u];
                }
                Append(&group_u.numbers_in_group, group_v.numbers_in_group...);

                // delete group_v
                *group_v = Group{};
                group_v.active_group = false; // redundent
            }
            case (group_u != nil) || (group_v != nil): {
                // one is in a group

                // make it so u is the one in the group
                if group_u == nil {
                    Swap(&u, &v);
                    Swap(&group_u, &group_v);
                }

                // add v to the group, with its blocks
                Append(&group_u.numbers_in_group, v);
                number_to_group[v] = number_to_group[u];
            }

            default: { panic("unreachable!"); }
        }
    }

    for _, pair := range pairs {
        u, v := pair[0], pair[1];
        connect_pair(u, v);
    }

    // inialize byte arrays
    for i := range groups {
        group := &groups[i];
        if !group.active_group { continue; }

        group.byte_array = make([]byte, len(group.numbers_in_group));
    }

    // fill byte arrays
    for i := range s {
        c := s[i];

        group := get_group(i);
        if group == nil { continue; }
        group.byte_array[group.byte_array_index] = c;
        group.byte_array_index += 1;
    }

    // sort byte arrays
    for i := range groups {
        group := &groups[i];
        if !group.active_group { continue; }

        // sort to make the "lexicographically smallest" order.
        slices.Sort(group.byte_array);
        group.byte_array_index = 0;
    }

    result := strings.Builder{};
    for i := range s {
        c := s[i];

        group := get_group(i);
        if group != nil {
            c = group.byte_array[group.byte_array_index];
            group.byte_array_index += 1;
        }
        result.WriteByte(c);
    }

    return result.String();
}

// sometimes your variable names are long
func Swap[T any](a, b *T) {
    if a == b { return; }
    *a, *b = *b, *a;
}

func Append[T any](slice *[]T, items ...T) *T {
    *slice = append(*slice, items...);
    return &(*slice)[len(*slice)-1];
}
