package main

import (
	"math/bits"
	"strconv"
	"strings"
)


type Binary_Indexed_Tree struct {
    tree []int;
    n    int;
}

func New_Binary_Indexed_Tree(n int) *Binary_Indexed_Tree {
    return &Binary_Indexed_Tree{tree: make([]int, n+1), n: n};
}

func lowbit(x int) int { return x & -x; }

func (b *Binary_Indexed_Tree) Update(x, v int) {
    for x <= b.n {
        b.tree[x] ^= v;
        x += lowbit(x);
    }
}

func (b *Binary_Indexed_Tree) Query(x int) int {
    result := 0;
    for x > 0 {
        result ^= b.tree[x];
        x -= lowbit(x);
    }
    return result;
}

func (b *Binary_Indexed_Tree) UpdateRange(l, r, v int) {
    b.Update(l, v);
    b.Update(r+1, v);
}

func palindromePath(n int, edges [][]int, s string, queries []string) []bool {
    graph := make([][]int, n);
    for _, edge := range edges {
        u, v := edge[0], edge[1];
        graph[u] = append(graph[u], v);
        graph[v] = append(graph[v], u);
    }

    LOG := bits.Len(uint(n));
    fa := make([][]int, n);
    for i := range fa {
        fa[i] = make([]int, LOG);
    }

    dep := make([]int, n);
    l := make([]int, n);
    r := make([]int, n);
    timer := 0;
    var dfs func(u, p int)
    dfs = func(u, p int) {
        timer++;
        l[u] = timer;
        fa[u][0] = p;
        for _, v := range graph[u] {
            if v == p { continue; }
            dep[v] = dep[u] + 1;
            dfs(v, u);
        }
        r[u] = timer;
    }
    dfs(0, 0);

    for j := 1; j < LOG; j++ {
        for i := 0; i < n; i++ {
            fa[i][j] = fa[fa[i][j-1]][j-1];
        }
    }

    lowest_common_ansestor := func(u, v int) int {
        if dep[u] < dep[v] { u, v = v, u; }
        diff := dep[u] - dep[v];
        for i := range LOG {
            if (diff>>i)&1 == 1 {
                u = fa[u][i];
            }
        }
        if u == v { return u; }
        for i := LOG - 1; i >= 0; i-- {
            if fa[u][i] != fa[v][i] {
                u = fa[u][i];
                v = fa[v][i];
            }
        }
        return fa[u][0];
    }

    bit := New_Binary_Indexed_Tree(n + 1);
    chars := []byte(s);
    for i := range n {
        bit.UpdateRange(l[i], r[i], 1<<(chars[i]-'a'));
    }

    answers := []bool{};
    for _, q := range queries {
        parts := strings.Fields(q);
        if parts[0] == "update" {
            u, _ := strconv.Atoi(parts[1]);
            c := parts[2][0];
            bit.UpdateRange(l[u], r[u], (1<<(chars[u]-'a'))^(1<<(c-'a')));
            chars[u] = c;
        } else {
            u, _ := strconv.Atoi(parts[1]);
            v, _ := strconv.Atoi(parts[2]);
            w := lowest_common_ansestor(u, v);
            mask := bit.Query(l[u]) ^ bit.Query(l[v]) ^ (1 << (chars[w] - 'a'));
            answers = append(answers, bits.OnesCount(uint(mask)) <= 1);
        }
    }
    return answers;
}

