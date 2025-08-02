package models

import "time"

// SafeUser 安全的用戶響應結構，不包含敏感信息
type SafeUser struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Nickname  string    `json:"nickname"`
	Bio       string    `json:"bio"`
	Avatar    string    `json:"avatar"`
	Role      int       `json:"role"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SafeBlog 安全的博客響應結構，包含安全的作者信息
type SafeBlog struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Summary   string    `json:"summary"`
	AuthorID  int       `json:"author_id"`
	Author    SafeUser  `json:"author"`
	Status    int       `json:"status"`
	ViewCount int       `json:"view_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ToSafeUser 將 User 模型轉換為 SafeUser
func (u *User) ToSafeUser() SafeUser {
	return SafeUser{
		ID:        u.ID,
		Username:  u.Username,
		Nickname:  u.Nickname,
		Bio:       u.Bio,
		Avatar:    u.Avatar,
		Role:      u.Role,
		Status:    u.Status,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// ToSafeBlog 將 Blog 模型轉換為 SafeBlog
func (b *Blog) ToSafeBlog() SafeBlog {
	return SafeBlog{
		ID:        b.ID,
		Title:     b.Title,
		Content:   b.Content,
		Summary:   b.Summary,
		AuthorID:  b.AuthorID,
		Author:    b.Author.ToSafeUser(),
		Status:    b.Status,
		ViewCount: b.ViewCount,
		CreatedAt: b.CreatedAt,
		UpdatedAt: b.UpdatedAt,
	}
}

// ToSafeUserSlice 將 User 切片轉換為 SafeUser 切片
func ToSafeUserSlice(users []User) []SafeUser {
	safeUsers := make([]SafeUser, len(users))
	for i, user := range users {
		safeUsers[i] = user.ToSafeUser()
	}
	return safeUsers
}

// ToSafeBlogSlice 將 Blog 切片轉換為 SafeBlog 切片
func ToSafeBlogSlice(blogs []Blog) []SafeBlog {
	safeBlogs := make([]SafeBlog, len(blogs))
	for i, blog := range blogs {
		safeBlogs[i] = blog.ToSafeBlog()
	}
	return safeBlogs
}