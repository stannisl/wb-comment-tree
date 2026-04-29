package comment

import (
	"time"

	"github.com/google/uuid"
)

type Comment struct {
	ParentID *uuid.UUID
	ID       uuid.UUID

	AuthorName string
	Content    string
	Path       string

	CreatedAt time.Time
	Children  []*Comment
}

// BuildTree собирает плоский дерево комментариев из слайса комментариев
func BuildTree(flat []*Comment) *Comment {
	index := make(map[uuid.UUID]*Comment, len(flat))

	for _, c := range flat {
		index[c.ID] = c
	}

	var root *Comment
	for _, c := range flat {
		if c.ParentID == nil {
			root = c
			continue
		}

		if parent, ok := index[*c.ParentID]; ok {
			parent.Children = append(parent.Children, c)
		}
	}

	return root
}
