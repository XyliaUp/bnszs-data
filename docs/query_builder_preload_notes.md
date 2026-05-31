# 查询构建器预加载逻辑调整说明

## 改动目的
将预加载操作从条件筛选后移到条件筛选前，使查询能够基于预加载后的值进行搜索，而不仅仅是基于外键值。

## 改动概述
在以下方法中调整了预加载逻辑的位置：

1. `Find()` 方法
   - 原流程：条件筛选 → 排序 → 分页 → 预加载
   - 新流程：复制数据 → 预加载 → 条件筛选 → 排序 → 分页

2. `FindMap()` 方法
   - 原流程：条件筛选 → 排序 → 分页 → 预加载 → 字段过滤
   - 新流程：复制数据 → 预加载 → 条件筛选 → 排序 → 分页 → 字段过滤

## 改动原因
用户搜索的是预加载后的值（如文本描述），而不是存储在主表中的外键ID。之前的实现中，预加载发生在筛选之后，导致无法基于预加载后的值进行搜索。

## 改动影响
- 搜索功能现在可以匹配预加载后的值
- 查询结果更加符合用户期望
- 性能可能略有下降（因为现在需要对所有数据进行预加载，而不仅仅是筛选后的结果）

## 注意事项
1. 不要将预加载逻辑移回筛选之后，否则会导致搜索功能无法基于预加载值工作
2. 复制原始数据是必要的，以避免修改原始数据集
3. 虽然性能略有下降，但这是实现正确功能所必需的权衡

## 代码示例
### 改动前的 Find 方法
```go
func (q *QueryBuilder[T]) Find() []T {
    // 1. 应用条件过滤
    var results []T
    for _, item := range q.data {
        if q.matchConditions(item) {
            results = append(results, item)
        }
    }

    // 2. 应用排序
    if q.sortField != "" {
        q.sortResults(&results)
    }

    // 3. 应用分页
    // ...

    // 4. 应用预加载
    q.preload(&results)

    return results
}
```

### 改动后的 Find 方法
```go
func (q *QueryBuilder[T]) Find() []T {
    // 1. 复制原始数据以避免修改
    var allItems []T = make([]T, len(q.data))
    copy(allItems, q.data)

    // 2. 应用预加载到所有数据
    q.preload(&allItems)

    // 3. 应用条件过滤
    var results []T
    for _, item := range allItems {
        if q.matchConditions(item) {
            results = append(results, item)
        }
    }

    // 4. 应用排序
    // ...

    // 5. 应用分页
    // ...

    return results
}
```

---
最后更新时间: 2023-11-10 10:30:00