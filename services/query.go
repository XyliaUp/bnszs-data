package services

import (
	"bnszs-data/models"
	"fmt"
	"reflect"
	"strings"
)

// 查询构建器
type QueryBuilder[T models.TableModel] struct {
	data          []T
	conditions    []Condition
	orConditions  [][]Condition
	sortField     string
	sortDesc      bool
	limit         int
	offset        int
	preloadFields []string
	references    []models.IReference
	selectFields  []string // 要返回的字段列表
}

// 表示查询条件
type Condition struct {
	Field    string
	Operator string
	Value    interface{}
}

// 创建一个新的查询构建器
func NewQuery[T models.TableModel](data []T) *QueryBuilder[T] {
	return &QueryBuilder[T]{
		data:          data,
		preloadFields: []string{},
		selectFields:  []string{},
	}
}

// 添加预加载字段
func (q *QueryBuilder[T]) Preload(fields ...string) *QueryBuilder[T] {
	q.preloadFields = append(q.preloadFields, fields...)
	return q
}

// Select 指定要返回的字段
func (q *QueryBuilder[T]) Select(fields ...string) *QueryBuilder[T] {
	q.selectFields = append(q.selectFields, fields...)
	return q
}

// 设置用于预加载的引用数据
func (q *QueryBuilder[T]) SetReferences(references []models.IReference) *QueryBuilder[T] {
	q.references = references
	return q
}

// 为查询构建器添加引用数据（支持值类型切片）
func WithReferences[T models.TableModel, R any](qb *QueryBuilder[T], slice []R) *QueryBuilder[T] {
	// 检查R是否实现了models.IReference接口（通过指针接收器）
	var sample R
	if _, ok := interface{}(&sample).(models.IReference); ok {
		// 创建指针切片
		ptrs := make([]models.IReference, len(slice))
		for i := range slice {
			ptrs[i] = interface{}(&slice[i]).(models.IReference)
		}
		return qb.SetReferences(ptrs)
	}

	// 如果R已经是指针类型并实现了IReference接口
	if _, ok := interface{}(sample).(models.IReference); ok {
		ptrs := make([]models.IReference, len(slice))
		for i := range slice {
			ptrs[i] = interface{}(slice[i]).(models.IReference)
		}
		return qb.SetReferences(ptrs)
	}

	panic("类型不实现models.IReference接口")
}

// 添加查询条件 (AND 逻辑)
func (q *QueryBuilder[T]) Where(field string, operator string, value interface{}) *QueryBuilder[T] {
	q.conditions = append(q.conditions, Condition{
		Field:    field,
		Operator: operator,
		Value:    value,
	})
	return q
}

// 添加OR条件组
func (q *QueryBuilder[T]) Or(fieldsAndOperators [][2]string, values []interface{}) *QueryBuilder[T] {
	if len(fieldsAndOperators) != len(values) {
		panic("fieldsAndOperators 和 values 的长度必须相同")
	}

	var orGroup []Condition
	for i, fo := range fieldsAndOperators {
		orGroup = append(orGroup, Condition{
			Field:    fo[0],
			Operator: fo[1],
			Value:    values[i],
		})
	}

	q.orConditions = append(q.orConditions, orGroup)
	return q
}

// 添加OR模糊查询条件组
func (q *QueryBuilder[T]) OrLike(fields []string, value string) *QueryBuilder[T] {
	var orGroup []Condition
	for _, field := range fields {
		orGroup = append(orGroup, Condition{
			Field:    field,
			Operator: "like",
			Value:    value,
		})
	}

	q.orConditions = append(q.orConditions, orGroup)
	return q
}

// 添加模糊查询条件
func (q *QueryBuilder[T]) Like(field string, value string) *QueryBuilder[T] {
	return q.Where(field, "like", value)
}

// 添加等于条件
func (q *QueryBuilder[T]) Eq(field string, value interface{}) *QueryBuilder[T] {
	return q.Where(field, "=", value)
}

// 排序
func (q *QueryBuilder[T]) Order(field string, desc bool) *QueryBuilder[T] {
	q.sortField = field
	q.sortDesc = desc
	return q
}

// 设置限制
func (q *QueryBuilder[T]) Limit(limit int) *QueryBuilder[T] {
	q.limit = limit
	return q
}

// 设置偏移
func (q *QueryBuilder[T]) Offset(offset int) *QueryBuilder[T] {
	q.offset = offset
	return q
}

// 根据selectFields过滤返回的字段
func (q *QueryBuilder[T]) filterFields(results []T) []map[string]interface{} {
	if len(q.selectFields) == 0 {
		// 如果没有指定字段，直接返回原始结果
		rawResults := make([]map[string]interface{}, len(results))
		for i, item := range results {
			v := reflect.ValueOf(item)
			rawItem := make(map[string]interface{})
			for j := 0; j < v.NumField(); j++ {
				field := v.Field(j)
				fieldName := v.Type().Field(j).Name
				rawItem[fieldName] = field.Interface()
			}
			rawResults[i] = rawItem
		}
		return rawResults
	}

	// 根据selectFields过滤字段
	filteredResults := make([]map[string]interface{}, len(results))
	for i, item := range results {
		v := reflect.ValueOf(item)
		filteredItem := make(map[string]interface{})
		for _, fieldName := range q.selectFields {
			field := v.FieldByName(fieldName)
			if !field.IsValid() {
				// 尝试查找小写开头的字段（可能是未导出字段）
				field = v.FieldByName(strings.ToLower(fieldName[:1]) + fieldName[1:])
				if !field.IsValid() {
					continue
				}
			}
			filteredItem[fieldName] = field.Interface()
		}
		filteredResults[i] = filteredItem
	}
	return filteredResults
}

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

// Find 执行查询并返回结果
func (q *QueryBuilder[T]) Find() []T {
	// 准备数据
	allItems := q.prepareData()

	// 应用条件过滤
	results := q.filterData(allItems)

	// 应用排序
	if q.sortField != "" {
		q.sortResults(&results)
	}

	// 应用分页
	start := q.offset
	end := q.offset + q.limit
	if start >= len(results) {
		return []T{}
	}
	if end > len(results) {
		end = len(results)
	}
	if q.limit > 0 {
		results = results[start:end]
	}

	return results
}

// FindMap 执行查询并返回过滤后的字段结果
func (q *QueryBuilder[T]) FindMap() []map[string]interface{} {
	// 准备数据
	allItems := q.prepareData()

	// 应用条件过滤
	results := q.filterData(allItems)

	// 应用排序
	if q.sortField != "" {
		q.sortResults(&results)
	}

	// 应用分页
	start := q.offset
	end := q.offset + q.limit
	if start >= len(results) {
		return []map[string]interface{}{}
	}
	if end > len(results) {
		end = len(results)
	}
	if q.limit > 0 {
		results = results[start:end]
	}

	// 过滤字段
	return q.filterFields(results)
}

// FindWithCount 同时返回结果和总数
func (q *QueryBuilder[T]) FindWithCount() ([]T, int) {
	// 准备数据
	allItems := q.prepareData()

	// 应用条件过滤
	results := q.filterData(allItems)
	totalCount := len(results)

	// 应用排序
	if q.sortField != "" {
		q.sortResults(&results)
	}

	// 应用分页
	start := q.offset
	end := q.offset + q.limit
	if start >= len(results) {
		return []T{}, totalCount
	}
	if end > len(results) {
		end = len(results)
	}
	if q.limit > 0 {
		results = results[start:end]
	}

	return results, totalCount
}

// FindMapWithCount 同时返回映射结果和总数
func (q *QueryBuilder[T]) FindMapWithCount() ([]map[string]interface{}, int) {
	// 准备数据
	allItems := q.prepareData()

	// 应用条件过滤
	results := q.filterData(allItems)
	totalCount := len(results)

	// 应用排序
	if q.sortField != "" {
		q.sortResults(&results)
	}

	// 应用分页
	start := q.offset
	end := q.offset + q.limit
	if start >= len(results) {
		return []map[string]interface{}{}, totalCount
	}
	if end > len(results) {
		end = len(results)
	}
	if q.limit > 0 {
		results = results[start:end]
	}

	// 过滤字段
	return q.filterFields(results), totalCount
}

// 处理预加载字段
func (q *QueryBuilder[T]) preload(results *[]T) {
	if len(q.preloadFields) == 0 || len(q.references) == 0 {
		return
	}

	// 构建引用映射表以提高查找效率
	refMap := make(map[string]interface{})
	for _, ref := range q.references {
		refMap[ref.GetReferenceKey()] = ref.GetReferenceValue()
	}

	// 为每个结果项处理预加载字段
	for i := range *results {
		item := &(*results)[i]
		v := reflect.ValueOf(item).Elem()

		for _, fieldName := range q.preloadFields {
			// 尝试获取字段
			field := v.FieldByName(fieldName)
			if !field.IsValid() || !field.CanSet() {
				// 尝试查找小写开头的字段（可能是未导出字段）
				field = v.FieldByName(strings.ToLower(fieldName[:1]) + fieldName[1:])
				if !field.IsValid() || !field.CanSet() {
					continue
				}
			}

			// 获取字段值作为键
			key := ""
			if field.Kind() == reflect.String {
				key = field.String()
			} else if field.Kind() == reflect.Int || field.Kind() == reflect.Int8 || field.Kind() == reflect.Int16 || field.Kind() == reflect.Int32 || field.Kind() == reflect.Int64 {
				key = fmt.Sprintf("%d", field.Int())
			} else if field.Kind() == reflect.Uint || field.Kind() == reflect.Uint8 || field.Kind() == reflect.Uint16 || field.Kind() == reflect.Uint32 || field.Kind() == reflect.Uint64 {
				key = fmt.Sprintf("%d", field.Uint())
			} else {
				// 不支持的类型，跳过
				continue
			}

			// 查找并设置引用值
			if refValue, exists := refMap[key]; exists {
				// 根据字段类型设置值
				refValueRef := reflect.ValueOf(refValue)
				if refValueRef.Type().AssignableTo(field.Type()) {
					field.Set(refValueRef)
				} else if field.Kind() == reflect.String {
					// 尝试转换为字符串
					field.SetString(fmt.Sprintf("%v", refValue))
				}
			}
		}
	}
}

// 返回符合条件的记录数
func (q *QueryBuilder[T]) Count() int {
	// 准备数据
	allItems := q.prepareData()

	// 计算符合条件的记录数
	count := 0
	for _, item := range allItems {
		if q.matchConditions(item) {
			count++
		}
	}
	return count
}

// 检查项目是否符合所有条件
func (q *QueryBuilder[T]) matchConditions(item T) bool {
	// 检查 AND 条件
	for _, cond := range q.conditions {
		if !q.matchCondition(item, cond) {
			return false
		}
	}

	// 检查 OR 条件组
	if len(q.orConditions) > 0 {
		matchAnyOrGroup := false
		for _, orGroup := range q.orConditions {
			matchGroup := false
			for _, cond := range orGroup {
				if q.matchCondition(item, cond) {
					matchGroup = true
					break
				}
			}
			if matchGroup {
				matchAnyOrGroup = true
				break
			}
		}
		if !matchAnyOrGroup {
			return false
		}
	}

	return true
}

// 检查项目是否符合单个条件
func (q *QueryBuilder[T]) matchCondition(item T, cond Condition) bool {
	v := reflect.ValueOf(item)
	field := v.FieldByName(cond.Field)
	if !field.IsValid() {
		// 尝试查找小写开头的字段（可能是未导出字段）
		field = v.FieldByName(strings.ToLower(cond.Field[:1]) + cond.Field[1:])
		if !field.IsValid() {
			return false
		}
	}

	fieldValue := field.Interface()

	switch cond.Operator {
	case "=":
		return fieldValue == cond.Value
	case "like":
		strValue, ok := fieldValue.(string)
		if !ok {
			return false
		}
		searchValue, ok := cond.Value.(string)
		if !ok {
			return false
		}
		return strings.Contains(strings.ToLower(strValue), strings.ToLower(searchValue))
	default:
		return false
	}
}

// 对结果进行排序
func (q *QueryBuilder[T]) sortResults(results *[]T) {
	if len(*results) <= 1 || q.sortField == "" {
		return
	}

	// 使用反射获取字段值并进行排序
	slice := *results
	for i := 0; i < len(slice)-1; i++ {
		for j := 0; j < len(slice)-i-1; j++ {
			shouldSwap := q.compare(slice[j], slice[j+1])
			if shouldSwap {
				slice[j], slice[j+1] = slice[j+1], slice[j]
			}
		}
	}
}

// 比较两个项目的排序字段
func (q *QueryBuilder[T]) compare(a, b T) bool {
	aValue := q.getFieldValue(a, q.sortField)
	bValue := q.getFieldValue(b, q.sortField)

	if aValue == nil || bValue == nil {
		return false
	}

	// 根据不同类型进行比较
	switch v := aValue.(type) {
	case string:
		bStr, ok := bValue.(string)
		if !ok {
			return false
		}
		if q.sortDesc {
			return v > bStr
		} else {
			return v < bStr
		}
	case int, int8, int16, int32, int64:
		// 转换为int64进行比较
		aInt := reflect.ValueOf(aValue).Int()
		bInt := reflect.ValueOf(bValue).Int()
		if q.sortDesc {
			return aInt > bInt
		} else {
			return aInt < bInt
		}
	case uint, uint8, uint16, uint32, uint64:
		// 转换为uint64进行比较
		aUint := reflect.ValueOf(aValue).Uint()
		bUint := reflect.ValueOf(bValue).Uint()
		if q.sortDesc {
			return aUint > bUint
		} else {
			return aUint < bUint
		}
	case float32, float64:
		// 转换为float64进行比较
		aFloat := reflect.ValueOf(aValue).Float()
		bFloat := reflect.ValueOf(bValue).Float()
		if q.sortDesc {
			return aFloat > bFloat
		} else {
			return aFloat < bFloat
		}
	default:
		// 未知类型，不进行排序
		return false
	}
}

// 获取字段值
func (q *QueryBuilder[T]) getFieldValue(item T, fieldName string) interface{} {
	v := reflect.ValueOf(item)
	field := v.FieldByName(fieldName)
	if !field.IsValid() {
		// 尝试查找小写开头的字段（可能是未导出字段）
		field = v.FieldByName(strings.ToLower(fieldName[:1]) + fieldName[1:])
		if !field.IsValid() {
			return nil
		}
	}

	return field.Interface()
}
