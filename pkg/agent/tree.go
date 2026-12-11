package agent

import (
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/tree"
)

type (
	// LeveledList is a flat tree: each item's Level nests it below the closest
	// preceding item with a lower level.
	LeveledList []LeveledListItem
	// LeveledListItem is a single entry of a LeveledList.
	LeveledListItem struct {
		Level int
		Text  string
	}
)

// TreeNode is the agent-mode representation of a single tree entry.
type TreeNode struct {
	Text     string     `json:"text"`
	Children []TreeNode `json:"children,omitempty"`
}

// TreeJSON is the agent-mode representation of a tree.
type TreeJSON struct {
	Nodes []TreeNode `json:"nodes"`
}

// Tree renders a leveled list, emitting nested JSON in agent mode and a
// lipgloss tree otherwise.
//
// Commands should prefer this over rendering a tree directly: box-drawing
// characters are not something an agent can parse, and this keeps both paths
// in one call rather than requiring every command to branch.
//
// The flat, level-based LeveledList is rebuilt into real nesting:
//
//	{"nodes":[{"text":"kubectl","children":[{"text":"clusters"}]}]}
func Tree(list LeveledList) error {
	return Render(
		func() any { return TreeNodes(list) },
		func() error {
			_, err := lipgloss.Println(treeOf(TreeNodes(list).Nodes))
			return err
		},
	)
}

// TreeNodes converts a leveled list into its nested agent-mode representation.
//
// It is exported for commands that need to embed a tree in a larger payload
// rather than emit one on its own; most callers want Tree instead.
//
// Items whose level skips more than one step below their predecessor are
// attached to the nearest available parent, matching how Tree renders them,
// rather than rejecting input a command already considers valid.
func TreeNodes(list LeveledList) TreeJSON {
	ret := TreeJSON{Nodes: []TreeNode{}}

	// parents[i] is the node currently open at level i; appending to its
	// Children requires a pointer, since TreeNode values are copied.
	var parents []*TreeNode

	for _, item := range list {
		node := TreeNode{Text: item.Text}

		// Clamped into range: a negative level is treated as a root, and one
		// that skips more than a step falls back to the deepest open parent.
		level := min(max(item.Level, 0), len(parents))

		if level == 0 {
			ret.Nodes = append(ret.Nodes, node)
			parents = []*TreeNode{&ret.Nodes[len(ret.Nodes)-1]}

			continue
		}

		parent := parents[level-1]
		parent.Children = append(parent.Children, node)

		parents = append(parents[:level], &parent.Children[len(parent.Children)-1])
	}

	return ret
}

// treeOf builds the lipgloss tree from the nesting TreeNodes already resolved.
func treeOf(nodes []TreeNode) *tree.Tree {
	ret := tree.New()

	for _, node := range nodes {
		if len(node.Children) == 0 {
			ret.Child(node.Text)
		} else {
			ret.Child(treeOf(node.Children).Root(node.Text))
		}
	}

	return ret
}
