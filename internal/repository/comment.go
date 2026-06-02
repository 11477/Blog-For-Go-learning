package repository

import (
	"database/sql"

	"github.com/yincharm/go-learn/internal/model"
)

type CommentRepo struct {
	db *sql.DB
}

func NewCommentRepo(db *sql.DB) *CommentRepo {
	return &CommentRepo{db: db}
}

func (r *CommentRepo) ListByPostID(postID int) ([]model.Comment, error) {
	rows, err := r.db.Query(
		"SELECT c.id, c.content, c.post_id, c.user_id, u.username, c.created_at "+
			"FROM comments c JOIN users u ON c.user_id = u.id "+
			"WHERE c.post_id = ? ORDER BY c.created_at", postID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []model.Comment
	for rows.Next() {
		var c model.Comment
		if err := rows.Scan(&c.ID, &c.Content, &c.PostID, &c.UserID, &c.Username, &c.CreatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, nil
}

func (r *CommentRepo) Create(content string, postID, userID int) (*model.Comment, error) {
	result, err := r.db.Exec(
		"INSERT INTO comments (content, post_id, user_id) VALUES (?, ?, ?)",
		content, postID, userID,
	)
	if err != nil {
		return nil, err
	}

	id, _ := result.LastInsertId()
	var c model.Comment
	err = r.db.QueryRow(
		"SELECT id, content, post_id, user_id, created_at FROM comments WHERE id = ?", id,
	).Scan(&c.ID, &c.Content, &c.PostID, &c.UserID, &c.CreatedAt)
	if err != nil {
		return nil, err
	}

	var username string
	r.db.QueryRow("SELECT username FROM users WHERE id = ?", userID).Scan(&username)
	c.Username = username

	return &c, nil
}

func (r *CommentRepo) FindByID(id int) (*model.Comment, error) {
	var c model.Comment
	err := r.db.QueryRow(
		"SELECT id, content, post_id, user_id FROM comments WHERE id = ?", id,
	).Scan(&c.ID, &c.Content, &c.PostID, &c.UserID)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CommentRepo) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM comments WHERE id = ?", id)
	return err
}
