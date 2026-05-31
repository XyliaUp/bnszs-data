package game

import (
	"bnszs-data/models"
)

// RandomStoreItemDisplay 模型
type RandomStoreItemDisplay struct {
	models.Record
	Id                int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	RandomStoreType   RandomStoreItemDisplayRandomStoreType `bns:"random-store-type;max:0;default:none" json:"random-store-type" xml:"random-store-type,attr"`
	DisplayItem       string `bns:"display-item;max:0" json:"display-item" xml:"display-item,attr"`
	DrawGroup         RandomStoreItemDisplayDrawGroup `bns:"draw-group;max:0;default:none" json:"draw-group" xml:"draw-group,attr"`
	ProbabilityGroup  RandomStoreItemDisplayProbabilityGroup `bns:"probability-group;max:0;default:none" json:"probability-group" xml:"probability-group,attr"`
	NewArrival        bool `bns:"new-arrival;max:0;default:n" json:"new-arrival" xml:"new-arrival,attr"`
}

// 指定表名
func (RandomStoreItemDisplay) TableName() string {
	return "RandomStoreItemDisplayData.xml"
}

// 指定版本
func (RandomStoreItemDisplay) TableVersion() string {
	return "0.3"
}


// RandomStoreItemDisplayRandomStoreType 枚举类型定义
type RandomStoreItemDisplayRandomStoreType string

const (
	RandomStoreItemDisplayRandomStoreType_NONE RandomStoreItemDisplayRandomStoreType = "none"
	RandomStoreItemDisplayRandomStoreType_PAID RandomStoreItemDisplayRandomStoreType = "paid"
	RandomStoreItemDisplayRandomStoreType_FREE RandomStoreItemDisplayRandomStoreType = "free"
)

func (t *RandomStoreItemDisplayRandomStoreType) UnmarshalText(text []byte) error {
	*t = RandomStoreItemDisplayRandomStoreType(string(text))
	return nil
}


// RandomStoreItemDisplayDrawGroup 枚举类型定义
type RandomStoreItemDisplayDrawGroup string

const (
	RandomStoreItemDisplayDrawGroup_NONE RandomStoreItemDisplayDrawGroup = "none"
	RandomStoreItemDisplayDrawGroup_PREMIUM RandomStoreItemDisplayDrawGroup = "premium"
	RandomStoreItemDisplayDrawGroup_NORMAL RandomStoreItemDisplayDrawGroup = "normal"
)

func (t *RandomStoreItemDisplayDrawGroup) UnmarshalText(text []byte) error {
	*t = RandomStoreItemDisplayDrawGroup(string(text))
	return nil
}


// RandomStoreItemDisplayProbabilityGroup 枚举类型定义
type RandomStoreItemDisplayProbabilityGroup string

const (
	RandomStoreItemDisplayProbabilityGroup_NONE RandomStoreItemDisplayProbabilityGroup = "none"
	RandomStoreItemDisplayProbabilityGroup_RARE RandomStoreItemDisplayProbabilityGroup = "rare"
	RandomStoreItemDisplayProbabilityGroup_NORMAL RandomStoreItemDisplayProbabilityGroup = "normal"
)

func (t *RandomStoreItemDisplayProbabilityGroup) UnmarshalText(text []byte) error {
	*t = RandomStoreItemDisplayProbabilityGroup(string(text))
	return nil
}

