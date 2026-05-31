package game

import (
	"bnszs-data/models"
)

// CostGroup 模型
type CostGroup struct {
	models.Record
	Id              int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher       CostGroupPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	Item            []string `bns:"item;repeat:8;max:0" json:"item" xml:"item,attr"`
	ItemAmount      []int16 `bns:"item-amount;repeat:8;min:-32768;max:32767;default:0" json:"item-amount" xml:"item-amount,attr"`
	ItemTotalCount  int8 `bns:"item-total-count;min:-128;max:127;default:0" json:"item-total-count" xml:"item-total-count,attr"`
	Money           int64 `bns:"money;min:-9223372036854775807;max:9223372036854775807;default:0" json:"money" xml:"money,attr"`
}

// 指定表名
func (CostGroup) TableName() string {
	return "CostGroupData.xml"
}

// 指定版本
func (CostGroup) TableVersion() string {
	return "1.0"
}


// CostGroupPublisher 枚举类型定义
type CostGroupPublisher string

const (
	CostGroupPublisher_NONE CostGroupPublisher = "NONE"
	CostGroupPublisher_NCK CostGroupPublisher = "NCK"
	CostGroupPublisher_NCA CostGroupPublisher = "NCA"
	CostGroupPublisher_NCJ CostGroupPublisher = "NCJ"
	CostGroupPublisher_NCT CostGroupPublisher = "NCT"
	CostGroupPublisher_INV CostGroupPublisher = "INV"
	CostGroupPublisher_TX CostGroupPublisher = "TX"
	CostGroupPublisher_NCK_NEO_GOLD CostGroupPublisher = "NCK_NEO_GOLD"
)

func (t *CostGroupPublisher) UnmarshalText(text []byte) error {
	*t = CostGroupPublisher(string(text))
	return nil
}

