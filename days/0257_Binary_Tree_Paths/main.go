package main

import "strconv"

type TreeNode struct {
    Val int
    Left *TreeNode
    Right *TreeNode
}

func binaryTreePaths(root *TreeNode) []string {
    result := make([]string, 0);

    var recur func(node *TreeNode, current string);
    recur = func(node *TreeNode, current string) {
        if node.Left == nil && node.Right == nil {
            result = append(result, current);

        } else {
            if node.Left  != nil { recur(node.Left , current + "->" + strconv.Itoa(node.Left .Val)); }
            if node.Right != nil { recur(node.Right, current + "->" + strconv.Itoa(node.Right.Val)); }
        }
    }

    if root != nil { recur(root, strconv.Itoa(root.Val)); }

    return result;
}
