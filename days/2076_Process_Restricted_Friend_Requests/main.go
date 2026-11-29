package main

func friendRequests(n int, restrictions [][]int, requests [][]int) []bool {
    type Person struct {
        group int;
        blocks []int;
    }
    people := make([]Person, n);

    const NO_GROUP = -1;
    for i := range people { people[i].group = NO_GROUP; }

    for _, restriction := range restrictions {
        u, v := restriction[0], restriction[1];

        Append(&people[u].blocks, v); 
        Append(&people[v].blocks, u); 
    }

    type Group struct {
        people_in_group         Set[int];

        // set of all people this set cannot be friends with
        cannot_be_friends_with  Set[int];
    }
    groups := make([]Group, 0);


    make_friends := func(u, v int) bool {
        person_u, person_v := &people[u], &people[v];

        switch true {
            case (person_u.group == NO_GROUP) && (person_v.group == NO_GROUP): {
                // both are not apart of a group
                //
                // just check if they cannot be friends

                // slow array check
                for _, other_person := range person_u.blocks {
                    if other_person == v {
                        return false; // cannot be friends
                    }
                }

                // can be firends!

                // make friends
                group_index := len(groups);
                new_group := Append(&groups, Group{});

                new_group.people_in_group.Add(v, u);

                new_group.cannot_be_friends_with.Add(person_u.blocks...);
                new_group.cannot_be_friends_with.Add(person_v.blocks...);

                person_u.group = group_index;
                person_v.group = group_index;

                return true;
            }
            case (person_u.group != NO_GROUP) && (person_v.group != NO_GROUP): {
                // both are in a group

                // already friends check
                if person_u.group == person_v.group { return true; }

                group_u, group_v := &groups[person_u.group], &groups[person_v.group];

                // slow intersection checks.
                if check_any_intersection(&group_u.cannot_be_friends_with, &group_v.people_in_group) { return false; }
                if check_any_intersection(&group_v.cannot_be_friends_with, &group_u.people_in_group) { return false; }

                // no overlap, join groups

                // make u the bigger number of people in group
                if group_u.people_in_group.Length() < group_v.people_in_group.Length() {
                    Swap(&u, &v);
                    Swap(&person_u, &person_v);
                    Swap(&group_u, &group_v);
                }


                // gross inner map thing
                for person, _ := range group_v.people_in_group.inner_map {
                    people[person].group = person_u.group;
                }
                group_u.people_in_group.Join_With(&group_v.people_in_group);

                // chose smaller of the 2 cannot_be_friends_with set's
                if group_u.cannot_be_friends_with.Length() < group_v.cannot_be_friends_with.Length() {
                    // swap so u has bigger set.
                    Swap(&group_u.cannot_be_friends_with, &group_v.cannot_be_friends_with);
                }
                group_u.cannot_be_friends_with.Join_With(&group_v.cannot_be_friends_with);

                // delete group_v
                *group_v = Group{};

                return true;
            }
            case (person_u.group != NO_GROUP) || (person_v.group != NO_GROUP): {
                // one is in a group

                // make it so u is the one in the group
                if person_u.group == NO_GROUP {
                    Swap(&u, &v);
                    Swap(&person_u, &person_v);
                }

                the_group := &groups[person_u.group];

                // check if someone in the group blocks v
                if the_group.cannot_be_friends_with.Contains(v) { return false; }
                // we dont need to check if v blocks somone in the group.

                // add v to the group, with its blocks
                the_group.people_in_group.Add(v);
                the_group.cannot_be_friends_with.Add(person_v.blocks...);
                person_v.group = person_u.group;

                return true;
            }

            default: { panic("unreachable!"); }
        }
    }


    result := make([]bool, len(requests));
    for request_index, request := range requests {
        u, v := request[0], request[1];

        // fmt.Println("==============", request_index, "==============");
        result[request_index] = make_friends(u, v);
        // fmt.Println("request:", request, "friends:", result[request_index], "people:", people, "groups:", groups);
    }
    return result;
}

type Set[T comparable] struct {
    inner_map map[T]struct{};
}

func (set *Set[T]) Add(items ...T) {
    if set.inner_map == nil { set.inner_map = make(map[T]struct{}); }

    for _, item := range items {
        set.inner_map[item] = struct{}{};
    }
}

func (set *Set[T]) Contains(item T) bool {
    _, found := set.inner_map[item];
    return found;
}

func (set *Set[T]) Join_With(other *Set[T]) {
    for item, _ := range other.inner_map { set.Add(item); }
}

func (set *Set[T]) Length() int { return len(set.inner_map); }


func check_any_intersection[T comparable](a, b *Set[T]) bool {
    // make 'a' smaller
    if a.Length() > b.Length() { Swap(&a, &b); }

    for item, _ := range a.inner_map {
        if b.Contains(item) { return true; }
    }
    return false;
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
