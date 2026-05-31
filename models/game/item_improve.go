package game

import (
	"bnszs-data/models"
)

// ItemImprove 模型
type ItemImprove struct {
	models.Record
	Id                            int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Level                         int8 `bns:"level;key:true;required:true;max:127" json:"level" xml:"level,attr"`
	Alias                         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher                     ItemImprovePublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	CostMainBrand                 []string `bns:"cost-main-brand;repeat:5;max:0" json:"cost-main-brand" xml:"cost-main-brand,attr"`
	CostMainItem                  []string `bns:"cost-main-item;repeat:5;max:0" json:"cost-main-item" xml:"cost-main-item,attr"`
	CostMainItemCount             []int16 `bns:"cost-main-item-count;repeat:5;max:30000;default:0" json:"cost-main-item-count" xml:"cost-main-item-count,attr"`
	CostSubItem1                  []string `bns:"cost-sub-item-1;repeat:8;max:0" json:"cost-sub-item-1" xml:"cost-sub-item-1,attr"`
	CostSubItemCount1             []int16 `bns:"cost-sub-item-count-1;repeat:8;max:30000;default:0" json:"cost-sub-item-count-1" xml:"cost-sub-item-count-1,attr"`
	CostSubItem2                  []string `bns:"cost-sub-item-2;repeat:8;max:0" json:"cost-sub-item-2" xml:"cost-sub-item-2,attr"`
	CostSubItemCount2             []int16 `bns:"cost-sub-item-count-2;repeat:8;max:30000;default:0" json:"cost-sub-item-count-2" xml:"cost-sub-item-count-2,attr"`
	CostSubItem3                  []string `bns:"cost-sub-item-3;repeat:8;max:0" json:"cost-sub-item-3" xml:"cost-sub-item-3,attr"`
	CostSubItemCount3             []int16 `bns:"cost-sub-item-count-3;repeat:8;max:30000;default:0" json:"cost-sub-item-count-3" xml:"cost-sub-item-count-3,attr"`
	CostSubItem4                  []string `bns:"cost-sub-item-4;repeat:8;max:0" json:"cost-sub-item-4" xml:"cost-sub-item-4,attr"`
	CostSubItemCount4             []int16 `bns:"cost-sub-item-count-4;repeat:8;max:30000;default:0" json:"cost-sub-item-count-4" xml:"cost-sub-item-count-4,attr"`
	CostSubItem5                  []string `bns:"cost-sub-item-5;repeat:8;max:0" json:"cost-sub-item-5" xml:"cost-sub-item-5,attr"`
	CostSubItemCount5             []int16 `bns:"cost-sub-item-count-5;repeat:8;max:30000;default:0" json:"cost-sub-item-count-5" xml:"cost-sub-item-count-5,attr"`
	CostMoney                     []int32 `bns:"cost-money;repeat:5;default:0" json:"cost-money" xml:"cost-money,attr"`
	SuccessProbability            []int16 `bns:"success-probability;repeat:5;max:1000;default:0" json:"success-probability" xml:"success-probability,attr"`
	UseSuccessProbability         []bool `bns:"use-success-probability;repeat:5;max:0;default:n" json:"use-success-probability" xml:"use-success-probability,attr"`
	MileageEnable                 bool `bns:"mileage-enable;max:0;default:n" json:"mileage-enable" xml:"mileage-enable,attr"`
	MileageSave                   []bool `bns:"mileage-save;repeat:5;max:0;default:n" json:"mileage-save" xml:"mileage-save,attr"`
	MileageRandomDistribution     []string `bns:"mileage-random-distribution;repeat:5;max:0" json:"mileage-random-distribution" xml:"mileage-random-distribution,attr"`
	CostItemDiscountMinimumValue  []int8 `bns:"cost-item-discount-minimum-value;repeat:5;max:100;default:0" json:"cost-item-discount-minimum-value" xml:"cost-item-discount-minimum-value,attr"`
	SuccessOptionListId           int32 `bns:"success-option-list-id;min:-2147483647;default:0" json:"success-option-list-id" xml:"success-option-list-id,attr"`
	SuccessOptionSlotNumber       int8 `bns:"success-option-slot-number;max:127;default:0" json:"success-option-slot-number" xml:"success-option-slot-number,attr"`
	FailLevelDiff                 []int8 `bns:"fail-level-diff;repeat:5;max:127;default:0" json:"fail-level-diff" xml:"fail-level-diff,attr"`
	FixedAllOption                bool `bns:"fixed-all-option;max:0;default:n" json:"fixed-all-option" xml:"fixed-all-option,attr"`
	SuccessOptionListIdAll        []int32 `bns:"success-option-list-id-all;repeat:5;default:0" json:"success-option-list-id-all" xml:"success-option-list-id-all,attr"`
	SuccessOptionListIdAllCount   int8 `bns:"success-option-list-id-all-count;max:127;default:0" json:"success-option-list-id-all-count" xml:"success-option-list-id-all-count,attr"`
}

// 指定表名
func (ItemImprove) TableName() string {
	return "ItemImproveData.xml"
}

// 指定版本
func (ItemImprove) TableVersion() string {
	return "8.0"
}


// ItemImprovePublisher 枚举类型定义
type ItemImprovePublisher string

const (
	ItemImprovePublisher_NONE ItemImprovePublisher = "NONE"
	ItemImprovePublisher_NCK ItemImprovePublisher = "NCK"
	ItemImprovePublisher_NCA ItemImprovePublisher = "NCA"
	ItemImprovePublisher_NCJ ItemImprovePublisher = "NCJ"
	ItemImprovePublisher_NCT ItemImprovePublisher = "NCT"
	ItemImprovePublisher_INV ItemImprovePublisher = "INV"
	ItemImprovePublisher_TX ItemImprovePublisher = "TX"
	ItemImprovePublisher_NCK_NEO_GOLD ItemImprovePublisher = "NCK_NEO_GOLD"
)

func (t *ItemImprovePublisher) UnmarshalText(text []byte) error {
	*t = ItemImprovePublisher(string(text))
	return nil
}

