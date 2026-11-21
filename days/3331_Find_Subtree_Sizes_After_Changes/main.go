package main

func findSubtreeSizes(parents []int, s string) []int {
    num_nodes := len(parents);

    type Node struct {
        index   int;
        letter  byte;

        parent    int;
        children  []int;

        // after the change happens
        new_parent    int;
        new_children  []int;
    };

    nodes := make([]Node, num_nodes);

    for node, node_parent := range parents {
        nodes[node].index  = node;
        nodes[node].letter = s[node] - 'a';

        nodes[node].parent     = node_parent;
        nodes[node].new_parent = node_parent;

        if node != 0 {
            Append(&nodes[node_parent].children,     node);
            // Append(&nodes[node_parent].new_children, node);
        }
    }

    var recur func(node int, last_seen [26]int);
    recur = func(node int, last_seen [26]int) {
        node_info := &nodes[node];

        new_parent := last_seen[node_info.letter];
        if new_parent != -1 {
            node_info.new_parent = new_parent;
        }

        // add as new child to new parent
        if node_info.new_parent != -1 {
            Append(&nodes[node_info.new_parent].new_children, node);
        }

        last_seen[node_info.letter] = node;
        for _, child := range node_info.children {
            recur(child, last_seen);
        }
    }
    last_seen := [26]int{};
    for i := range last_seen { last_seen[i] = -1; }
    recur(0, last_seen);


    result := make([]int, num_nodes);

    var count_children func(node int) int;
    count_children = func(node int) int {
        // number of children is number of direct children plus their children
        num_children := len(nodes[node].new_children);
        for _, child := range nodes[node].new_children {
            num_children += count_children(child);
        }

        result[node] = num_children + 1;

        return num_children;
    }

    count_children(0); // start at the root

    return result;
}

func Append[T any](slice *[]T, items ...T) *T {
    *slice = append(*slice, items...);
    return &(*slice)[len(*slice)-1];
}
