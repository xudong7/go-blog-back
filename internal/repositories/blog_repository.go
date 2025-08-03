package repositories

import (
	"go-blog-back/internal/db"
	"go-blog-back/internal/models"
)

// 创建新的博客
func CreateBlog(blog *models.Blog) error {
	return db.GetMysqlConn().Create(blog).Error
}

// 根据ID获取博客
func GetBlogByID(id int) (*models.Blog, error) {
	var blog models.Blog
	if err := db.GetMysqlConn().
		Preload("Author").
		Where("id = ?", id).
		First(&blog).Error; err != nil {
		return nil, err
	}
	return &blog, nil
}

// 获取博客列表
func GetBlogs(page, limit int, status *int) ([]models.Blog, int64, error) {
	var blogs []models.Blog
	var total int64

	query := db.GetMysqlConn().Model(&models.Blog{})

	if status != nil {
		query = query.Where("status = ?", *status)
	}

	// 总数查询
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取带有作者的分页结果
	if err := query.Preload("Author").
		Offset((page - 1) * limit).
		Limit(limit).
		Order("created_at DESC").
		Find(&blogs).Error; err != nil {
		return nil, 0, err
	}

	return blogs, total, nil
}

// 根据作者ID获取博客列表
func GetBlogsByAuthorID(authorID int, page, limit int) ([]models.Blog, int64, error) {
	var blogs []models.Blog
	var total int64

	query := db.GetMysqlConn().Model(&models.Blog{}).Where("author_id = ?", authorID)

	// 总数查询
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取带有作者的分页结果
	if err := query.Preload("Author").
		Offset((page - 1) * limit).
		Limit(limit).
		Order("created_at DESC").
		Find(&blogs).Error; err != nil {
		return nil, 0, err
	}

	return blogs, total, nil
}

// 更新博客
func UpdateBlog(blog *models.Blog) error {
	return db.GetMysqlConn().Save(blog).Error
}

// 删除博客
func DeleteBlog(id int) error {
	return db.GetMysqlConn().Delete(&models.Blog{}, id).Error
}

// IncrementViewCount 增加博客浏览量
func IncrementViewCount(id int) error {
	return db.GetMysqlConn().
		Model(&models.Blog{}).
		Where("id = ?", id).
		UpdateColumn("view_count", db.GetMysqlConn().Raw("view_count + 1")).Error
}

// GetAllBlogs 获取所有博客（用于Elasticsearch同步）
func GetAllBlogs() ([]models.Blog, error) {
	var blogs []models.Blog
	if err := db.GetMysqlConn().
		Preload("Author").
		Find(&blogs).Error; err != nil {
		return nil, err
	}
	return blogs, nil
}

// GetRecentBlogs 获取最近N小时的博客（用于增量同步）
func GetRecentBlogs(hours int) ([]models.Blog, error) {
	var blogs []models.Blog
	if err := db.GetMysqlConn().
		Preload("Author").
		Where("updated_at >= DATE_SUB(NOW(), INTERVAL ? HOUR)", hours).
		Find(&blogs).Error; err != nil {
		return nil, err
	}
	return blogs, nil
}
