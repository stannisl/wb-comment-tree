package handlers

import (
	"time"

	"github.com/google/uuid"
	commentdomain "github.com/stannisl/wb-comment-tree/internal/domain/comment"
)

type CreateCommentDTO struct {
	ParentID   *uuid.UUID `json:"parent_id"`
	AuthorName string     `json:"author_name"`
	Comment    string     `json:"comment"`
}

type CommentsResponse struct {
	ID       uuid.UUID  `json:"id"`
	ParentID *uuid.UUID `json:"parent_id"`

	AuthorName string              `json:"author_name"`
	Content    string              `json:"content"`
	CreatedAt  time.Time           `json:"created_at"`
	Children   []*CommentsResponse `json:"children"`
	Path       string              `json:"path"`
}

func mapToDTO(d commentdomain.Comment) CommentsResponse {
	children := make([]*CommentsResponse, 0, len(d.Children))
	for i, child := range d.Children {
		res := mapToDTO(*child)
		children[i] = &res
	}

	return CommentsResponse{
		ID:         d.ID,
		ParentID:   d.ParentID,
		AuthorName: d.AuthorName,
		Content:    d.Content,
		CreatedAt:  d.CreatedAt,
		Path:       d.Path,
		Children:   children,
	}
}
