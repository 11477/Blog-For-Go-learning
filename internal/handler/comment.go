package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yincharm/go-learn/internal/service"
)

type CommentHandler struct {
	commentService *service.CommentService
	postService    *service.PostService
}

func NewCommentHandler(cs *service.CommentService, ps *service.PostService) *CommentHandler {
	return &CommentHandler{commentService: cs, postService: ps}
}

func (h *CommentHandler) Create(c *gin.Context) {
	postID, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")
	content := c.PostForm("content")

	_, err := h.commentService.Create(content, postID, userID)
	if err != nil {
		c.HTML(http.StatusBadRequest, "post.html", templateData(c, gin.H{"Error": err.Error()}))
		return
	}
	c.Redirect(http.StatusFound, "/posts/"+strconv.Itoa(postID))
}

func (h *CommentHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")

	if err := h.commentService.Delete(id, userID); err != nil {
		c.HTML(http.StatusForbidden, "post.html", templateData(c, gin.H{"Error": err.Error()}))
		return
	}
	c.Redirect(http.StatusFound, "/")
}

// --- API methods ---

func (h *CommentHandler) APICreate(c *gin.Context) {
	postID, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")
	content := c.PostForm("content")

	if c.GetHeader("Content-Type") == "application/json" {
		var input struct {
			Content string `json:"content" binding:"required"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		content = input.Content
	}

	comment, err := h.commentService.Create(content, postID, userID)
	if err != nil {
		if c.GetHeader("Content-Type") == "application/json" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		} else {
			c.Redirect(http.StatusFound, "/posts/"+strconv.Itoa(postID))
		}
		return
	}

	if c.GetHeader("Content-Type") == "application/json" {
		c.JSON(http.StatusCreated, comment)
	} else {
		c.Redirect(http.StatusFound, "/posts/"+strconv.Itoa(postID))
	}
}

func (h *CommentHandler) APIDelete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")
	if err := h.commentService.Delete(id, userID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
