package game

import (
	"bnszs-data/models"
)

// GlyphPage 模型
type GlyphPage struct {
	models.Record
	Page           int8 `bns:"page;key:true;required:true;min:1;max:10" json:"page" xml:"page,attr"`
	Alias          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher      GlyphPagePublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	Name           string `bns:"name;max:0" json:"name" xml:"name,attr"`
	CostMoney      int32 `bns:"cost-money;default:0" json:"cost-money" xml:"cost-money,attr"`
	CostItem       []string `bns:"cost-item;repeat:4;max:0" json:"cost-item" xml:"cost-item,attr"`
	CostItemCount  []int16 `bns:"cost-item-count;repeat:4;max:30000;default:0" json:"cost-item-count" xml:"cost-item-count,attr"`
}

// 指定表名
func (GlyphPage) TableName() string {
	return "GlyphPageData.xml"
}

// 指定版本
func (GlyphPage) TableVersion() string {
	return "2.0"
}


// GlyphPagePublisher 枚举类型定义
type GlyphPagePublisher string

const (
	GlyphPagePublisher_NONE GlyphPagePublisher = "NONE"
	GlyphPagePublisher_NCK GlyphPagePublisher = "NCK"
	GlyphPagePublisher_NCA GlyphPagePublisher = "NCA"
	GlyphPagePublisher_NCJ GlyphPagePublisher = "NCJ"
	GlyphPagePublisher_NCT GlyphPagePublisher = "NCT"
	GlyphPagePublisher_INV GlyphPagePublisher = "INV"
	GlyphPagePublisher_TX GlyphPagePublisher = "TX"
	GlyphPagePublisher_NCK_NEO_GOLD GlyphPagePublisher = "NCK_NEO_GOLD"
)

func (t *GlyphPagePublisher) UnmarshalText(text []byte) error {
	*t = GlyphPagePublisher(string(text))
	return nil
}

