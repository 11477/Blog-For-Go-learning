package repository

import (
	"database/sql"

	"github.com/yincharm/go-learn/internal/model"
)

type PostRepo struct {
	db *sql.DB
}

func NewPostRepo(db *sql.DB) *PostRepo {
	return &PostRepo{db: db}
}

func (r *PostRepo) List() ([]model.Post, error) {
	rows, err := r.db.Query(
		"SELECT p.id, p.title, p.content, p.user_id, u.username, p.created_at, p.updated_at " +
			"FROM posts p JOIN users u ON p.user_id = u.id ORDER BY p.created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []model.Post
	for rows.Next() {
		var p model.Post
		if err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.UserID, &p.Username, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, nil
}

func (r *PostRepo) FindByID(id int) (*model.Post, error) {
	var p model.Post
	err := r.db.QueryRow(
		"SELECT p.id, p.title, p.content, p.user_id, u.username, p.created_at, p.updated_at "+
			"FROM posts p JOIN users u ON p.user_id = u.id WHERE p.id = ?", id,
	).Scan(&p.ID, &p.Title, &p.Content, &p.UserID, &p.Username, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PostRepo) Create(title, content string, userID int) (*model.Post, error) {
	result, err := r.db.Exec(
		"INSERT INTO posts (title, content, user_id) VALUES (?, ?, ?)",
		title, content, userID,
	)
	if err != nil {
		return nil, err
	}

	id, _ := result.LastInsertId()
	var p model.Post
	err = r.db.QueryRow(
		"SELECT id, title, content, user_id, created_at, updated_at FROM posts WHERE id = ?", id,
	).Scan(&p.ID, &p.Title, &p.Content, &p.UserID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}

	var username string
	r.db.QueryRow("SELECT username FROM users WHERE id = ?", userID).Scan(&username)
	p.Username = username

	return &p, nil
}

func (r *PostRepo) Update(id int, title, content string) error {
	_, err := r.db.Exec(
		"UPDATE posts SET title = ?, content = ? WHERE id = ?",
		title, content, id,
	)
	return err
}

func (r *PostRepo) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM posts WHERE id = ?", id)
	return err
}
