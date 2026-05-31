package game

import (
	"bnszs-data/models"
)

// DataPublisherVersion 模型
type DataPublisherVersion struct {
	models.Record
}

// 指定表名
func (DataPublisherVersion) TableName() string {
	return "DataPublisherVersionData.xml"
}

// 指定版本
func (DataPublisherVersion) TableVersion() string {
	return "1.0"
}

