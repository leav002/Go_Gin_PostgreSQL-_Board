package controller

import (
	"gogin-board/model"
	"gogin-board/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PostController struct {
	svc *service.PostService
}

func NewPostController(svc *service.PostService) *PostController {
	return &PostController{svc: svc}
}

// CreatePost (POST /posts)
// @Summary Create a new post
// @Description Create a new post with title and content
// @Tags posts
// @Accept json
// @Produce json
// @Param post body model.Post true "Post object"
// @Success 201 {object} model.Post
// @Router /posts [post]
// @Security BearerAuth
func (pc *PostController) CreatePost(c *gin.Context) {
	var post model.Post
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 미들웨어에서 넣어준 user_id 가져오기
	userID := uint(c.MustGet("user_id").(float64))
	post.UserID = userID

	if err := pc.svc.CreatePost(&post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, post)
}

// GetPosts (GET /posts)
// @Summary Get all posts
// @Description Retrieve a list of all posts
// @Tags posts
// @Produce json
// @Success 200 {array} model.Post
// @Router /posts [get]
// @Security BearerAuth
func (pc *PostController) GetPosts(c *gin.Context) {
	posts, err := pc.svc.GetAllPosts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, posts)
}

// GetPost (GET /posts/:id)
// @Summary Get a post by ID
// @Description Retrieve a specific post by its ID
// @Tags posts
// @Produce json
// @Param id path int true "Post ID"
// @Success 200 {object} model.Post
// @Failure 404 {object} map[string]string
// @Router /posts/{id} [get]
// @Security BearerAuth
func (pc *PostController) GetPost(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	post, err := pc.svc.GetPostByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}
	c.JSON(http.StatusOK, post)
}

// UpdatePost (PUT /posts/:id)
// @Summary Update an existing post
// @Description Update the title or content of a post. Only the author can update.
// @Tags posts
// @Accept json
// @Produce json
// @Param id path int true "Post ID"
// @Param post body model.Post true "Updated post object"
// @Success 200 {object} model.Post
// @Failure 403,404 {object} map[string]string
// @Router /posts/{id} [put]
// @Security BearerAuth
func (pc *PostController) UpdatePost(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := uint(c.MustGet("user_id").(float64))

	// 기존 글 가져와서 권한 확인
	existingPost, err := pc.svc.GetPostByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	if existingPost.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not the author of this post"})
		return
	}

	var post model.Post
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	post.ID = uint(id)
	post.UserID = userID

	if err := pc.svc.UpdatePost(&post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, post)
}

// DeletePost (DELETE /posts/:id)
// @Summary Delete a post
// @Description Delete a post by its ID. Only the author can delete.
// @Tags posts
// @Produce json
// @Param id path int true "Post ID"
// @Success 200 {object} map[string]string
// @Failure 403,404 {object} map[string]string
// @Router /posts/{id} [delete]
// @Security BearerAuth
func (pc *PostController) DeletePost(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := uint(c.MustGet("user_id").(float64))

	// 권한 확인
	existingPost, err := pc.svc.GetPostByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	if existingPost.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not the author of this post"})
		return
	}

	if err := pc.svc.DeletePost(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Post deleted successfully"})
}
