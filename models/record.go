package models

// 表模型接口
type TableModel interface {
	// 表名
	TableName() string
}

// 数据记录基类
type Record struct {
	Attributes map[string]string `json:"attributes"`
}

// 引用模型接口
type IReference interface {
	// GetReferenceKey 获取用于查找的键
	GetReferenceKey() string
	// GetReferenceValue 获取要设置的值
	GetReferenceValue() interface{}
}
