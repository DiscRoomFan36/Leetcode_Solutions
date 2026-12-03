package main

type Node struct {
    id int;
    // index it must be before
    must_be_before []int;

    // group its apart of
    group int;
}

type Group struct {
    id int;
    // groups it must be before
    must_be_before []int;

    // all the members in group. array of pointers to make code easier.
    members_of_group []*Node;
}

func sortItems(n int, m int, group_index []int, beforeItems [][]int) []int {
    nodes  := make([]Node,  n);
    groups := make([]Group, m);
    for i := range nodes  { nodes [i].id = i; }
    for i := range groups { groups[i].id = i; }

    // setup groups
    for node := range nodes {
        node_info       := &nodes[node];
        node_info.group  = group_index[node];

        if node_info.group == -1 {
            // make the node into a group of 1,
            new_group := Append(&groups, Group{id: len(groups)});
            node_info.group = new_group.id;
        }

        the_group := &groups[node_info.group];
        Append(&the_group.members_of_group, node_info);
    }

    for node := range nodes {
        node_info := &nodes[node];
        the_group := &groups[node_info.group];

        for _, must_come_before := range beforeItems[node] {
            other_info := &nodes[must_come_before];

            if other_info.group == node_info.group {
                // inner group order
                Append(&node_info.must_be_before, must_come_before);
            } else {
                // outer group order
                //
                // this whole group must be before the other group.
                Append(&the_group.must_be_before, other_info.group);
            }
        }
    }

    result := make([]int, 0, n);

    ok, group_order := topilogical_sort(groups);
    if !ok { return []int{}; }

    for _, group_index := range group_order {
        group := &groups[group_index];
        ok, member_order := topilogical_sort(group.members_of_group);
        if !ok { return []int{}; }

        for _, member_index := range member_order {
            node_info := group.members_of_group[member_index];
            Append(&result, node_info.id);
        }
    }

    return result;
}

func (node_info *Node)get_id()               int { return node_info.id; }
func (node_info *Node)get_must_be_before() []int { return node_info.must_be_before; }

func (group Group) get_id()               int { return group.id; }
func (group Group) get_must_be_before() []int { return group.must_be_before; }


type Topilogically_Sortable interface {
	get_id() int;
	get_must_be_before() []int;
}

func topilogical_sort[T Topilogically_Sortable](array []T) (bool, []int) {
    id_to_index := make(map[int]int);
    for index, item := range array {
        id_to_index[item.get_id()] = index;
    }

    // check if the graph has a cycle
    discovered := make([]bool, len(array));
    departure  := make([]int,  len(array));
    time := 0;

    result := make([]int, 0, len(array));

    // dfs
    var recur func(node int);
    recur =   func(node int) {
        discovered[node] = true;

        for _, other_id := range array[node].get_must_be_before() {
            other_index := id_to_index[other_id];

            if !discovered[other_index] { recur(other_index); }
        }

        departure[node] = time;
        time += 1;

        // smaller times are better, so if this turns out to
        // not be a cycle, this is the result.
        Append(&result, node);
    }

    for i := range array {
        if !discovered[i] { recur(i); }
    }

    for i := range array {
        for _, other_id := range array[i].get_must_be_before() {
            other_index := id_to_index[other_id];

            if departure[i] <= departure[other_index] {
                return false, []int{};
            }
        }
    }

    return true, result;
}


func Append[T any](slice *[]T, items ...T) *T {
    *slice = append(*slice, items...);
    return &(*slice)[len(*slice)-1];
}
