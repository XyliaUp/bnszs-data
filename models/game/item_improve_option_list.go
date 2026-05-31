package game

import (
	"bnszs-data/models"
)

// ItemImproveOptionList 模型
type ItemImproveOptionList struct {
	models.Record
	Id                                 int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Job                                models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	Alias                              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher                          ItemImproveOptionListPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	Option                             []string `bns:"option;repeat:50;max:0" json:"option" xml:"option,attr"`
	OptionWeight                       []int16 `bns:"option-weight;repeat:50;max:30000;default:0" json:"option-weight" xml:"option-weight,attr"`
	OptionWeightTotal                  int32 `bns:"option-weight-total;min:-2147483647;default:0" json:"option-weight-total" xml:"option-weight-total,attr"`
	DrawCostMoney                      []int32 `bns:"draw-cost-money;repeat:4;default:0" json:"draw-cost-money" xml:"draw-cost-money,attr"`
	DrawCostMainItem                   []string `bns:"draw-cost-main-item;repeat:4;max:0" json:"draw-cost-main-item" xml:"draw-cost-main-item,attr"`
	DrawCostMainItemCount              []int16 `bns:"draw-cost-main-item-count;repeat:4;max:30000;default:0" json:"draw-cost-main-item-count" xml:"draw-cost-main-item-count,attr"`
	DrawCostSubItem1                   []string `bns:"draw-cost-sub-item-1;repeat:6;max:0" json:"draw-cost-sub-item-1" xml:"draw-cost-sub-item-1,attr"`
	DrawCostSubItemCount1              []int16 `bns:"draw-cost-sub-item-count-1;repeat:6;max:30000;default:0" json:"draw-cost-sub-item-count-1" xml:"draw-cost-sub-item-count-1,attr"`
	DrawCostSubItem2                   []string `bns:"draw-cost-sub-item-2;repeat:6;max:0" json:"draw-cost-sub-item-2" xml:"draw-cost-sub-item-2,attr"`
	DrawCostSubItemCount2              []int16 `bns:"draw-cost-sub-item-count-2;repeat:6;max:30000;default:0" json:"draw-cost-sub-item-count-2" xml:"draw-cost-sub-item-count-2,attr"`
	DrawCostSubItem3                   []string `bns:"draw-cost-sub-item-3;repeat:6;max:0" json:"draw-cost-sub-item-3" xml:"draw-cost-sub-item-3,attr"`
	DrawCostSubItemCount3              []int16 `bns:"draw-cost-sub-item-count-3;repeat:6;max:30000;default:0" json:"draw-cost-sub-item-count-3" xml:"draw-cost-sub-item-count-3,attr"`
	DrawCostSubItem4                   []string `bns:"draw-cost-sub-item-4;repeat:6;max:0" json:"draw-cost-sub-item-4" xml:"draw-cost-sub-item-4,attr"`
	DrawCostSubItemCount4              []int16 `bns:"draw-cost-sub-item-count-4;repeat:6;max:30000;default:0" json:"draw-cost-sub-item-count-4" xml:"draw-cost-sub-item-count-4,attr"`
	SuccessionRandomOption             []string `bns:"succession-random-option;repeat:50;max:0" json:"succession-random-option" xml:"succession-random-option,attr"`
	SuccessionRandomOptionWeight       []int16 `bns:"succession-random-option-weight;repeat:50;max:30000;default:0" json:"succession-random-option-weight" xml:"succession-random-option-weight,attr"`
	SuccessionRandomOptionWeightTotal  int32 `bns:"succession-random-option-weight-total;min:-2147483647;default:0" json:"succession-random-option-weight-total" xml:"succession-random-option-weight-total,attr"`
}

// 指定表名
func (ItemImproveOptionList) TableName() string {
	return "ItemImproveOptionListData.xml"
}

// 指定版本
func (ItemImproveOptionList) TableVersion() string {
	return "6.0"
}


// ItemImproveOptionListPublisher 枚举类型定义
type ItemImproveOptionListPublisher string

const (
	ItemImproveOptionListPublisher_NONE ItemImproveOptionListPublisher = "NONE"
	ItemImproveOptionListPublisher_NCK ItemImproveOptionListPublisher = "NCK"
	ItemImproveOptionListPublisher_NCA ItemImproveOptionListPublisher = "NCA"
	ItemImproveOptionListPublisher_NCJ ItemImproveOptionListPublisher = "NCJ"
	ItemImproveOptionListPublisher_NCT ItemImproveOptionListPublisher = "NCT"
	ItemImproveOptionListPublisher_INV ItemImproveOptionListPublisher = "INV"
	ItemImproveOptionListPublisher_TX ItemImproveOptionListPublisher = "TX"
	ItemImproveOptionListPublisher_NCK_NEO_GOLD ItemImproveOptionListPublisher = "NCK_NEO_GOLD"
)

func (t *ItemImproveOptionListPublisher) UnmarshalText(text []byte) error {
	*t = ItemImproveOptionListPublisher(string(text))
	return nil
}

