CREATE TABLE IF NOT EXISTS users (
                                     id          INT AUTO_INCREMENT PRIMARY KEY,
                                     username    VARCHAR(50) UNIQUE NOT NULL,
    email       VARCHAR(100) UNIQUE NOT NULL,
    password    VARCHAR(255) NOT NULL,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
    );

CREATE TABLE IF NOT EXISTS posts (
                                     id          INT AUTO_INCREMENT PRIMARY KEY,
                                     title       VARCHAR(200) NOT NULL,
    content     TEXT NOT NULL,
    user_id     INT NOT NULL,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    INDEX idx_posts_user_id (user_id)
    );

CREATE TABLE IF NOT EXISTS comments (
                                        id          INT AUTO_INCREMENT PRIMARY KEY,
                                        content     TEXT NOT NULL,
                                        post_id     INT NOT NULL,
                                        user_id     INT NOT NULL,
                                        created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
                                        FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    INDEX idx_comments_post_id (post_id)
    );
