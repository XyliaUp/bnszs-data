package handlers

import (
	"fmt"
	"strconv"
	"sync"

	"bnszs-data/models"
)

// 包含所有游戏数据
type GameData struct {
	Tables map[string]interface{} `json:"tables"`
	cache  sync.Map               `json:"-"` // 缓存，不序列化
}

// 获取表数据的泛型方法，限制T必须实现TableModel接口
func GetTable[T models.TableModel](gameData *GameData, tableName string) []T {
	// 尝试从缓存获取
	cacheKey := fmt.Sprintf("%T:%s", *new(T), tableName)
	if cachedData, found := gameData.cache.Load(cacheKey); found {
		return cachedData.([]T)
	}

	// 从Tables获取数据
	if data, ok := gameData.Tables[tableName].([]T); ok {
		// 存入缓存
		gameData.cache.Store(cacheKey, data)
		return data
	}
	return nil
}

// 保留旧的GetTable函数以兼容现有代码
func (g *GameData) GetTableLegacy(tableName string) []models.TableModel {
	// 尝试从缓存获取
	cacheKey := fmt.Sprintf("%T:%s", *new(models.TableModel), tableName)
	if cachedData, found := g.cache.Load(cacheKey); found {
		return cachedData.([]models.TableModel)
	}

	// 从Tables获取数据
	if data, ok := g.Tables[tableName].([]models.TableModel); ok {
		// 存入缓存
		g.cache.Store(cacheKey, data)
		return data
	}
	return nil
}

// 辅助方法: 文本转数值
func SafeAtoi(s string, defaultValue int) int {
	if s == "" {
		return defaultValue
	}
	val, err := strconv.Atoi(s)
	if err != nil {
		return defaultValue
	}
	return val
}
