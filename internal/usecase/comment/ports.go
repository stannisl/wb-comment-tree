package comment

import (
	"context"

	"github.com/google/uuid"
	commentdomain "github.com/stannisl/wb-comment-tree/internal/domain/comment"
)

type Repository interface {
	CreateComment(ctx context.Context, comment *commentdomain.Comment) (*commentdomain.Comment, error)
	GetSubtreeByID(ctx context.Context, parentID *uuid.UUID) ([]*commentdomain.Comment, error)
	DeleteComment(ctx context.Context, id uuid.UUID) error
}

type CreateCommentParams struct {
	ParentID   *uuid.UUID
	AuthorName string
	Content    string
}

func (c CreateCommentParams) Valid() bool {
	if c.AuthorName == "" {
		return false
	}

	if c.Content == "" {
		return false
	}

	return true
}
