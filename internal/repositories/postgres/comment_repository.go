package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/dbpg"

	commentdomain "github.com/stannisl/wb-comment-tree/internal/domain/comment"
)

type CommentRepository struct {
	pool *dbpg.DB
}

func NewCommentRepository(pool *dbpg.DB) *CommentRepository {
	return &CommentRepository{pool: pool}
}

func (r *CommentRepository) GetSubtreeByID(ctx context.Context, parentID *uuid.UUID) ([]*commentdomain.Comment, error) {
	var rootPath string

	if parentID == nil {
		const nilQuery = `
								  SELECT id, author_name, path, parent_id, content, created_at
								  FROM comments WHERE parent_id IS NULL OR path <@ path::ltree
								  ORDER BY created_at ASC
								  `

		rows, err := r.pool.QueryContext(ctx, nilQuery)
		defer rows.Close()

		comments, err := rowsToSlice(rows)
		if err != nil {
			return nil, err
		}

		return comments, nil

	}

	const pathQuery = `SELECT path FROM comments WHERE id = $1`
	if err := r.pool.QueryRowContext(ctx, pathQuery, parentID).Scan(&rootPath); err != nil {
		return nil, err
	}

	const commentsQuery = `
						   SELECT id, author_name, path, parent_id, content, created_at
						   FROM comments WHERE path <@ $1::ltree
						   ORDER BY path, created_at ASC`

	rows, err := r.pool.QueryContext(ctx, commentsQuery, rootPath)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	comments, err := rowsToSlice(rows)
	if err != nil {
		return nil, err
	}

	return comments, nil
}

func (r *CommentRepository) GetByParentID(id uuid.UUID) (*commentdomain.Comment, error) {
	panic("not Implemented")
}

func (r *CommentRepository) CreateComment(ctx context.Context, comment *commentdomain.Comment) (*commentdomain.Comment, error) {
	var parentPath string

	if comment.ParentID != nil {
		const pathQuery = `SELECT path FROM comments WHERE id = $1`
		if err := r.pool.QueryRowContext(ctx, pathQuery, comment.ParentID).Scan(&parentPath); err != nil {
			return nil, err
		}
	}

	id := uuid.New()
	segment := strings.ReplaceAll(id.String(), "-", "")

	var path string
	if comment.ParentID != nil {
		path = string(parentPath) + "." + segment
	} else {
		path = segment
	}

	const query = `
		INSERT INTO comments (id, author_name, parent_id, path, content)
        VALUES ($1, $2, $3, $4::ltree, $5)
        RETURNING id, author_name, parent_id, path, Content, created_at`

	var c commentdomain.Comment
	err := r.pool.QueryRowContext(ctx, query, id, comment.AuthorName, comment.ParentID, path, comment.Content).Scan(
		&c.ID, &c.AuthorName, &c.ParentID, &c.Path, &c.Content, &c.CreatedAt,
	)
	return &c, err
}

func (r *CommentRepository) DeleteComment(ctx context.Context, id uuid.UUID) error {
	const query = `DELETE FROM comments WHERE id = $1`
	result, err := r.pool.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("%w: %s", commentdomain.ErrNotFound, id.String())
	}

	return nil
}

func rowsToSlice(rows *sql.Rows) ([]*commentdomain.Comment, error) {
	var comments []*commentdomain.Comment
	for rows.Next() {
		var c commentdomain.Comment
		if err := rows.Scan(
			&c.ID,
			&c.AuthorName,
			&c.Path,
			&c.ParentID,
			&c.Content,
			&c.CreatedAt,
		); err != nil {
			return nil, err
		}

		comments = append(comments, &c)
	}
	return comments, nil
}
