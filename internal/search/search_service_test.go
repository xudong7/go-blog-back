package search

import (
	"testing"
	"time"
)

// TestUpdateLastSyncCheck 测试同步检查时间更新
func TestUpdateLastSyncCheck(t *testing.T) {
	// 创建搜索服务实例（不依赖外部服务）
	searchService := &SearchService{}
	
	// 记录初始时间
	initialTime := lastSyncCheck
	
	// 等待一小段时间
	time.Sleep(10 * time.Millisecond)
	
	// 更新同步检查时间
	searchService.updateLastSyncCheck()
	
	// 验证时间是否更新
	syncCheckMutex.RLock()
	defer syncCheckMutex.RUnlock()
	
	if lastSyncCheck.Before(initialTime) || lastSyncCheck.Equal(initialTime) {
		t.Error("Last sync check time should be updated")
	}
	
	t.Log("Last sync check time update is working correctly")
}

// TestSyncStrategy 测试同步策略逻辑（不依赖外部服务）
func TestSyncStrategy(t *testing.T) {
	// 创建搜索服务实例
	searchService := &SearchService{}
	
	// 更新同步检查时间
	searchService.updateLastSyncCheck()
	
	// 验证时间是否更新
	syncCheckMutex.RLock()
	timeSinceLastCheck := time.Since(lastSyncCheck)
	syncCheckMutex.RUnlock()
	
	if timeSinceLastCheck > 5*time.Minute {
		t.Error("Time since last check should be less than 5 minutes")
	}
	
	t.Log("Sync strategy logic is working correctly")
}

// TestConcurrentSyncCheck 测试并发同步检查
func TestConcurrentSyncCheck(t *testing.T) {
	// 创建搜索服务实例
	searchService := &SearchService{}
	
	// 并发更新同步检查时间
	done := make(chan bool, 5)
	
	for i := 0; i < 5; i++ {
		go func() {
			searchService.updateLastSyncCheck()
			done <- true
		}()
	}
	
	// 等待所有goroutine完成
	for i := 0; i < 5; i++ {
		<-done
	}
	
	// 验证时间是否更新
	syncCheckMutex.RLock()
	if lastSyncCheck.IsZero() {
		t.Error("Last sync check time should be updated")
	}
	syncCheckMutex.RUnlock()
	
	t.Log("Concurrent sync check is working correctly")
}