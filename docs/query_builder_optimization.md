# QueryBuilder 优化说明

## 优化背景
原QueryBuilder中的Find、FindMap和Count方法存在重复的逻辑，包括数据复制、预加载和条件过滤，导致效率低下。

## 优化内容

### 1. 提取公共方法
- **prepareData()**: 负责数据复制和预加载逻辑
- **filterData(data []T) []T**: 负责条件过滤逻辑

### 2. 重构现有方法
- **Find()**: 使用公共方法减少重复代码
- **FindMap()**: 使用公共方法减少重复代码
- **Count()**: 使用公共方法减少重复代码

### 3. 添加新方法
- **FindWithCount() ([]T, int)**: 同时返回查询结果和总记录数
- **FindMapWithCount() ([]map[string]interface{}, int)**: 同时返回映射结果和总记录数

## 代码示例

### 公共方法实现
```go
// 内部方法：准备数据（复制+预加载）
func (q *QueryBuilder[T]) prepareData() []T {
	// 1. 复制原始数据以避免修改
	var allItems []T = make([]T, len(q.data))
	copy(allItems, q.data)

	// 2. 应用预加载到所有数据
	q.preload(&allItems)

	return allItems
}

// 内部方法：过滤数据
func (q *QueryBuilder[T]) filterData(data []T) []T {
	var results []T
	for _, item := range data {
		if q.matchConditions(item) {
			results = append(results, item)
		}
	}
	return results
}
```

### 新方法实现
```go
// FindWithCount 同时返回结果和总数
func (q *QueryBuilder[T]) FindWithCount() ([]T, int) {
	// 准备数据
	allItems := q.prepareData()

	// 应用条件过滤
	results := q.filterData(allItems)
	totalCount := len(results)

	// 应用排序和分页...

	return results, totalCount
}

// FindMapWithCount 同时返回映射结果和总数
func (q *QueryBuilder[T]) FindMapWithCount() ([]map[string]interface{}, int) {
	// 准备数据
	allItems := q.prepareData()

	// 应用条件过滤
	results := q.filterData(allItems)
	totalCount := len(results)

	// 应用排序和分页...

	// 过滤字段
	return q.filterFields(results), totalCount
}
```

## 使用示例

### 原使用方式
```go
// 分别调用FindMap和Count
items := qb.FindMap()
count := qb.Count()
```

### 新使用方式
```go
// 一次调用同时获取结果和总数
items, count := qb.FindMapWithCount()
```

## 注意事项
1. 新方法`FindWithCount`和`FindMapWithCount`提供了更高效的方式来同时获取结果和计数
2. 现有方法`Find`、`FindMap`和`Count`仍然可用，但已使用公共方法重构
3. 优化后的实现避免了重复的数据复制和预加载操作，提高了性能

最后更新时间: 2023-11-10 15:45:00