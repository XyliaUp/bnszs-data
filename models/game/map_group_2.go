package game

import (
	"bnszs-data/models"
)

// MapGroup2 模型
type MapGroup2 struct {
	models.Record
	Alias               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	QuestFilteringType  MapGroup2QuestFilteringType `bns:"quest-filtering-type;max:0;default:default" json:"quest-filtering-type" xml:"quest-filtering-type,attr"`
}

// 指定表名
func (MapGroup2) TableName() string {
	return "MapGroup2Data.xml"
}

// 指定版本
func (MapGroup2) TableVersion() string {
	return "0.1"
}


// MapGroup2QuestFilteringType 枚举类型定义
type MapGroup2QuestFilteringType string

const (
	MapGroup2QuestFilteringType_DEFAULT MapGroup2QuestFilteringType = "default"
	MapGroup2QuestFilteringType_CURRENT_GROUP_ONLY MapGroup2QuestFilteringType = "current-group-only"
)

func (t *MapGroup2QuestFilteringType) UnmarshalText(text []byte) error {
	*t = MapGroup2QuestFilteringType(string(text))
	return nil
}

