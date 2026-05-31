package game

import (
	"bnszs-data/models"
)

// IngameShopTab 模型
type IngameShopTab struct {
	models.Record
	Id            int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	StoreTabName  string `bns:"store-tab-name;max:0" json:"store-tab-name" xml:"store-tab-name,attr"`
	IsRetire      bool `bns:"is-retire;max:0;default:n" json:"is-retire" xml:"is-retire,attr"`
}

// 指定表名
func (IngameShopTab) TableName() string {
	return "IngameShopTabData.xml"
}

// 指定版本
func (IngameShopTab) TableVersion() string {
	return "1.0"
}

