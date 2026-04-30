package comment

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	commentdomain "github.com/stannisl/wb-comment-tree/internal/domain/comment"
)

type Service struct {
	repository Repository
}

func NewService(repo Repository) *Service {
	return &Service{repository: repo}
}

func (s *Service) CreateComment(ctx context.Context, input CreateCommentParams) (*commentdomain.Comment, error) {
	if !input.Valid() {
		return nil, fmt.Errorf("create_comment: %w", commentdomain.ErrInvalidInput)
	}

	comment := commentdomain.Comment{
		ParentID:   input.ParentID,
		AuthorName: input.AuthorName,
		Content:    input.Content,
	}

	created, err := s.repository.CreateComment(ctx, &comment)
	if err != nil {
		return nil, fmt.Errorf("create_comment: %w", err)
	}

	return created, nil
}

func (s *Service) GetComments(ctx context.Context, parentID *uuid.UUID) ([]*commentdomain.Comment, error) {
	comments, err := s.repository.GetSubtreeByID(ctx, parentID)
	if err != nil {
		return nil, fmt.Errorf("GetSubtreeByID: %w", err)
	}
	return comments, nil
}

func (s *Service) DeleteComment(ctx context.Context, id uuid.UUID) error {
	err := s.repository.DeleteComment(ctx, id)
	if err != nil {
		return fmt.Errorf("DeleteComment: %w", err)
	}
	return nil
}
