package search

import (
	"context"
	"encoding/json"
	"fmt"
	"go-blog-back/internal/db"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
)

// BlogDocument 博客文档结构
type BlogDocument struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Summary   string `json:"summary"`
	AuthorID  int    `json:"author_id"`
	Author    string `json:"author"`
	Status    int    `json:"status"`
	ViewCount int    `json:"view_count"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// SearchResult 搜索结果
type SearchResult struct {
	TotalHits int64           `json:"total_hits"`
	Hits      []BlogDocument `json:"hits"`
	Took      int             `json:"took"`
}

// BlogIndexManager 博客索引管理器
type BlogIndexManager struct {
	indexName string
	client    *elasticsearch.Client
}

// NewBlogIndexManager 创建博客索引管理器
func NewBlogIndexManager() *BlogIndexManager {
	return &BlogIndexManager{
		indexName: "blogs",
		client:    db.GetElasticsearchConn(),
	}
}

// CreateIndex 创建博客索引
func (m *BlogIndexManager) CreateIndex() error {
	mapping := `{
		"settings": {
			"number_of_shards": 1,
			"number_of_replicas": 1,
			"analysis": {
				"analyzer": {
					"standard_analyzer": {
						"type": "standard",
						"stopwords": "_english_"
					}
				}
			}
		},
		"mappings": {
			"properties": {
				"id": {"type": "integer"},
				"title": {
					"type": "text",
					"analyzer": "standard_analyzer"
				},
				"content": {
					"type": "text",
					"analyzer": "standard_analyzer"
				},
				"summary": {
					"type": "text",
					"analyzer": "standard_analyzer"
				},
				"author_id": {"type": "integer"},
				"author": {
					"type": "keyword"
				},
				"status": {"type": "integer"},
				"view_count": {"type": "integer"},
				"created_at": {"type": "date"},
				"updated_at": {"type": "date"}
			}
		}
	}`

	req := esapi.IndicesCreateRequest{
		Index: m.indexName,
		Body:  strings.NewReader(mapping),
	}

	res, err := req.Do(context.Background(), m.client)
	if err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("failed to create index: %s", res.Status())
	}

	return nil
}

// IndexBlog 索引单个博客
func (m *BlogIndexManager) IndexBlog(doc *BlogDocument) error {
	docJSON, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("failed to marshal blog document: %w", err)
	}

	req := esapi.IndexRequest{
		Index:      m.indexName,
		DocumentID: fmt.Sprintf("%d", doc.ID),
		Body:       strings.NewReader(string(docJSON)),
		Refresh:    "true",
	}

	res, err := req.Do(context.Background(), m.client)
	if err != nil {
		return fmt.Errorf("failed to index blog: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("failed to index blog: %s", res.Status())
	}

	return nil
}

// UpdateBlog 更新博客索引
func (m *BlogIndexManager) UpdateBlog(doc *BlogDocument) error {
	return m.IndexBlog(doc)
}

// DeleteBlog 删除博客索引
func (m *BlogIndexManager) DeleteBlog(id int) error {
	req := esapi.DeleteRequest{
		Index:      m.indexName,
		DocumentID: fmt.Sprintf("%d", id),
		Refresh:    "true",
	}

	res, err := req.Do(context.Background(), m.client)
	if err != nil {
		return fmt.Errorf("failed to delete blog from index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("failed to delete blog from index: %s", res.Status())
	}

	return nil
}

// SearchBlogs 搜索博客
func (m *BlogIndexManager) SearchBlogs(query string, page, limit int) (*SearchResult, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	from := (page - 1) * limit

	searchQuery := `{
		"query": {
			"bool": {
				"must": [
					{
						"multi_match": {
							"query": "%s",
							"fields": ["title^2", "content", "summary^1.5", "author^1.2"],
							"type": "best_fields",
							"fuzziness": "AUTO"
						}
					},
					{
						"term": {
							"status": 1
						}
					}
				]
			}
		},
		"highlight": {
			"fields": {
				"title": {},
				"content": {"fragment_size": 150, "number_of_fragments": 3},
				"summary": {"fragment_size": 100, "number_of_fragments": 2}
			},
			"pre_tags": ["<em>"],
			"post_tags": ["</em>"]
		},
		"from": %d,
		"size": %d,
		"sort": [
			{"_score": {"order": "desc"}},
			{"view_count": {"order": "desc"}},
			{"created_at": {"order": "desc"}}
		]
	}`

	searchQuery = fmt.Sprintf(searchQuery, query, from, limit)

	req := esapi.SearchRequest{
		Index: []string{m.indexName},
		Body:  strings.NewReader(searchQuery),
	}

	res, err := req.Do(context.Background(), m.client)
	if err != nil {
		return nil, fmt.Errorf("failed to search blogs: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("search error: %s", res.Status())
	}

	var searchResponse struct {
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				Source BlogDocument `json:"_source"`
				Highlight struct {
					Title   []string `json:"title"`
					Content []string `json:"content"`
					Summary []string `json:"summary"`
				} `json:"highlight"`
			} `json:"hits"`
		} `json:"hits"`
		Took int `json:"took"`
	}

	if err := json.NewDecoder(res.Body).Decode(&searchResponse); err != nil {
		return nil, fmt.Errorf("failed to decode search response: %w", err)
	}

	result := &SearchResult{
		TotalHits: searchResponse.Hits.Total.Value,
		Took:      searchResponse.Took,
	}

	for _, hit := range searchResponse.Hits.Hits {
		doc := hit.Source
		result.Hits = append(result.Hits, doc)
	}

	return result, nil
}

// IndexExists 检查索引是否存在
func (m *BlogIndexManager) IndexExists() (bool, error) {
	req := esapi.IndicesExistsRequest{
		Index: []string{m.indexName},
	}

	res, err := req.Do(context.Background(), m.client)
	if err != nil {
		return false, fmt.Errorf("failed to check index existence: %w", err)
	}
	defer res.Body.Close()

	return res.StatusCode == 200, nil
}

// IsIndexEmpty 检查索引是否为空
func (m *BlogIndexManager) IsIndexEmpty() (bool, error) {
	countQuery := `{
		"query": {
			"match_all": {}
		},
		"size": 0
	}`

	req := esapi.SearchRequest{
		Index: []string{m.indexName},
		Body:  strings.NewReader(countQuery),
	}

	res, err := req.Do(context.Background(), m.client)
	if err != nil {
		return false, fmt.Errorf("failed to check index count: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return false, fmt.Errorf("failed to check index count: %s", res.Status())
	}

	var countResponse struct {
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&countResponse); err != nil {
		return false, fmt.Errorf("failed to decode count response: %w", err)
	}

	return countResponse.Hits.Total.Value == 0, nil
}

// GetLastSyncTime 获取最后一次同步时间
func (m *BlogIndexManager) GetLastSyncTime() (time.Time, error) {
	// 查询最新的博客文档的更新时间
	searchQuery := `{
		"query": {
			"match_all": {}
		},
		"size": 1,
		"sort": [
			{"updated_at": {"order": "desc"}}
		]
	}`

	req := esapi.SearchRequest{
		Index: []string{m.indexName},
		Body:  strings.NewReader(searchQuery),
	}

	res, err := req.Do(context.Background(), m.client)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to get last sync time: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return time.Time{}, fmt.Errorf("failed to get last sync time: %s", res.Status())
	}

	var searchResponse struct {
		Hits struct {
			Hits []struct {
				Source BlogDocument `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&searchResponse); err != nil {
		return time.Time{}, fmt.Errorf("failed to decode last sync response: %w", err)
	}

	if len(searchResponse.Hits.Hits) == 0 {
		return time.Time{}, fmt.Errorf("no documents found in index")
	}

	// 解析最新文档的更新时间
	lastDoc := searchResponse.Hits.Hits[0].Source
	return time.Parse(time.RFC3339, lastDoc.UpdatedAt)
}