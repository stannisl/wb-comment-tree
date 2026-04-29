package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	commentdomain "github.com/stannisl/wb-comment-tree/internal/domain/comment"
	commentusecase "github.com/stannisl/wb-comment-tree/internal/usecase/comment"
	"github.com/wb-go/wbf/ginext"
)

type CommentHandler struct {
	usecase *commentusecase.Service
}

func NewCommentHandler(usecase *commentusecase.Service) *CommentHandler {
	return &CommentHandler{
		usecase: usecase,
	}
}

func (h *CommentHandler) CreateComment(c *ginext.Context) {
	ctx := c.Request.Context()

	var req CreateCommentDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	comment, err := h.usecase.CreateComment(ctx, commentusecase.CreateCommentParams{
		ParentID:   req.ParentID,
		AuthorName: req.AuthorName,
		Content:    req.Comment,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusOK, gin.H{"result": comment})
}

func (h *CommentHandler) DeleteByID(c *ginext.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid id: \"%s\"", id)})
		return
	}

	idUUID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.usecase.DeleteComment(ctx, idUUID)
	if err != nil {
		if errors.As(err, &commentdomain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, gin.H{"result": "ok"})
}

func (h *CommentHandler) GetByID(c *ginext.Context) {
	ctx := c.Request.Context()

	id := c.Query("parent")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid id: \"%s\"", id)})
		return
	}

	idUUID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	comments, err := h.usecase.GetComments(ctx, idUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	commentResponses := make([]*CommentsResponse, len(comments))
	for i, comment := range comments {
		mapped := mapToDTO(*comment)
		commentResponses[i] = &mapped
	}

	c.JSON(http.StatusOK, gin.H{"result": commentResponses})
}
