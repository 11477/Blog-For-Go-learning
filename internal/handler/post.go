package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yincharm/go-learn/internal/model"
	"github.com/yincharm/go-learn/internal/service"
)

// templateData 自动注入 User 到模板数据，让 nav 能显示登录状态
func templateData(c *gin.Context, data gin.H) gin.H {
	if data == nil {
		data = gin.H{}
	}
	if user, exists := c.Get("user"); exists {
		data["User"] = user
	}
	return data
}

type PostHandler struct {
	postService    *service.PostService
	commentService *service.CommentService
}

func NewPostHandler(ps *service.PostService, cs *service.CommentService) *PostHandler {
	return &PostHandler{postService: ps, commentService: cs}
}

func (h *PostHandler) Index(c *gin.Context) {
	posts, err := h.postService.List()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "index.html", templateData(c, gin.H{"Error": err.Error()}))
		return
	}
	c.HTML(http.StatusOK, "index.html", templateData(c, gin.H{"Posts": posts}))
}

func (h *PostHandler) Show(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	post, err := h.postService.FindByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "index.html", templateData(c, gin.H{"Error": "文章不存在"}))
		return
	}
	comments, _ := h.commentService.ListByPostID(id)
	c.HTML(http.StatusOK, "post.html", templateData(c, gin.H{"Post": post, "Comments": comments}))
}

func (h *PostHandler) New(c *gin.Context) {
	c.HTML(http.StatusOK, "create.html", templateData(c, gin.H{}))
}

func (h *PostHandler) Create(c *gin.Context) {
	userID := c.GetInt("user_id")
	title := c.PostForm("title")
	content := c.PostForm("content")

	post, err := h.postService.Create(title, content, userID)
	if err != nil {
		c.HTML(http.StatusBadRequest, "create.html", templateData(c, gin.H{"Error": err.Error()}))
		return
	}
	c.Redirect(http.StatusFound, "/posts/"+strconv.Itoa(post.ID))
}

func (h *PostHandler) Edit(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	post, err := h.postService.FindByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "index.html", templateData(c, gin.H{"Error": "文章不存在"}))
		return
	}
	c.HTML(http.StatusOK, "edit.html", templateData(c, gin.H{"Post": post}))
}

func (h *PostHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")
	title := c.PostForm("title")
	content := c.PostForm("content")

	if err := h.postService.Update(id, userID, title, content); err != nil {
		c.HTML(http.StatusForbidden, "edit.html", templateData(c, gin.H{"Error": err.Error()}))
		return
	}
	c.Redirect(http.StatusFound, "/posts/"+strconv.Itoa(id))
}

func (h *PostHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")

	if err := h.postService.Delete(id, userID); err != nil {
		c.HTML(http.StatusForbidden, "index.html", templateData(c, gin.H{"Error": err.Error()}))
		return
	}
	c.Redirect(http.StatusFound, "/")
}

// --- API methods ---

func (h *PostHandler) APIList(c *gin.Context) {
	posts, err := h.postService.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, posts)
}

func (h *PostHandler) APIShow(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	post, err := h.postService.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}
	c.JSON(http.StatusOK, post)
}

func (h *PostHandler) APICreate(c *gin.Context) {
	userID := c.GetInt("user_id")
	title := c.PostForm("title")
	content := c.PostForm("content")

	if c.GetHeader("Content-Type") == "application/json" {
		var input struct {
			Title   string `json:"title" binding:"required"`
			Content string `json:"content" binding:"required"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		title = input.Title
		content = input.Content
	}

	post, err := h.postService.Create(title, content, userID)
	if err != nil {
		if c.GetHeader("Content-Type") == "application/json" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		} else {
			c.HTML(http.StatusBadRequest, "create.html", templateData(c, gin.H{"Error": err.Error()}))
		}
		return
	}

	if c.GetHeader("Content-Type") == "application/json" {
		c.JSON(http.StatusCreated, post)
	} else {
		c.Redirect(http.StatusFound, "/posts/"+strconv.Itoa(post.ID))
	}
}

func (h *PostHandler) APIUpdate(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")
	var input struct {
		Title   string `json:"title" binding:"required"`
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.postService.Update(id, userID, input.Title, input.Content); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}

func (h *PostHandler) APIDelete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")
	if err := h.postService.Delete(id, userID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func currentUser(c *gin.Context) *model.User {
	if u, exists := c.Get("user"); exists {
		return u.(*model.User)
	}
	return nil
}
