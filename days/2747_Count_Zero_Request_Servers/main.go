package main

import (
	"cmp"
	"slices"
)

func countServers(n int, _logs [][]int, x int, queries []int) []int {
    type Log struct {
        server int;
        time int;
    };

    type Query_And_Index struct {
        query int;
        index int;
    }

    logs := make([]Log, len(_logs));
    for i, log := range _logs {
        server, time := log[0], log[1];
        logs[i] = Log{server, time};
    }

    queries_with_index := make([]Query_And_Index, len(queries));
    for i, query := range queries {
        queries_with_index[i] = Query_And_Index{query, i};
    }

    slices.SortFunc(logs,               func(a, b Log)             int { return cmp.Compare(a.time,  b.time ); });
    slices.SortFunc(queries_with_index, func(a, b Query_And_Index) int { return cmp.Compare(a.query, b.query); });

    result := make([]int, len(queries_with_index));

    server_map := make(map[int]int);
    num_servers_seen := 0;

    back, front := 0, 0;
    for _, query_with_index := range queries_with_index {
        lower, upper := query_with_index.query - x, query_with_index.query;

        for front < len(logs) && logs[front].time <= upper {
            if server_map[logs[front].server] == 0 {
                num_servers_seen += 1;
            }
            server_map[logs[front].server] += 1;
            front += 1;
        }
        for back < len(logs) && logs[back].time < lower {
            server_map[logs[back].server] -= 1;
            if server_map[logs[back].server] == 0 {
                num_servers_seen -= 1;
            }
            back += 1;
        }

        result[query_with_index.index] = n - num_servers_seen;
    }
    return result;
}
