package game

import (
	"bnszs-data/models"
)

// ItemRandomOptionGroup 模型
type ItemRandomOptionGroup struct {
	models.Record
	Id                               int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Job                              models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	Alias                            string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher                        ItemRandomOptionGroupPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	EffectList                       string `bns:"effect-list;max:0" json:"effect-list" xml:"effect-list,attr"`
	AbilityList                      []string `bns:"ability-list;repeat:3;max:0" json:"ability-list" xml:"ability-list,attr"`
	AbilityListTotalCount            int8 `bns:"ability-list-total-count;min:-128;max:127;default:0" json:"ability-list-total-count" xml:"ability-list-total-count,attr"`
	SkillBuildUpGroupList            []string `bns:"skill-build-up-group-list;repeat:3;max:0" json:"skill-build-up-group-list" xml:"skill-build-up-group-list,attr"`
	SkillBuildUpGroupListTotalCount  int8 `bns:"skill-build-up-group-list-total-count;min:-128;max:127;default:0" json:"skill-build-up-group-list-total-count" xml:"skill-build-up-group-list-total-count,attr"`
	SkillTrainByItemList             []string `bns:"skill-train-by-item-list;repeat:6;max:0" json:"skill-train-by-item-list" xml:"skill-train-by-item-list,attr"`
	SkillTrainByItemListTotalCount   int8 `bns:"skill-train-by-item-list-total-count;min:-128;max:127;default:0" json:"skill-train-by-item-list-total-count" xml:"skill-train-by-item-list-total-count,attr"`
	SkillTrainByItemListSelectMin    int8 `bns:"skill-train-by-item-list-select-min;max:6;default:0" json:"skill-train-by-item-list-select-min" xml:"skill-train-by-item-list-select-min,attr"`
	SkillTrainByItemListSelectMax    int8 `bns:"skill-train-by-item-list-select-max;max:6;default:0" json:"skill-train-by-item-list-select-max" xml:"skill-train-by-item-list-select-max,attr"`
	SkillTrainByItemListTitle        string `bns:"skill-train-by-item-list-title;max:0" json:"skill-train-by-item-list-title" xml:"skill-train-by-item-list-title,attr"`
	DuplicationEnable                bool `bns:"duplication-enable;max:0;default:n" json:"duplication-enable" xml:"duplication-enable,attr"`
	UnlimitedDraw                    bool `bns:"unlimited-draw;max:0;default:y" json:"unlimited-draw" xml:"unlimited-draw,attr"`
	DrawEnableCount                  int8 `bns:"draw-enable-count;min:-128;max:127;default:0" json:"draw-enable-count" xml:"draw-enable-count,attr"`
	DrawCostMoney                    []int32 `bns:"draw-cost-money;repeat:4;min:-2147483647;default:0" json:"draw-cost-money" xml:"draw-cost-money,attr"`
	DrawCostTotalCount               int8 `bns:"draw-cost-total-count;min:-128;max:127;default:0" json:"draw-cost-total-count" xml:"draw-cost-total-count,attr"`
	DrawCostMainItem                 []string `bns:"draw-cost-main-item;repeat:4;max:0" json:"draw-cost-main-item" xml:"draw-cost-main-item,attr"`
	DrawCostMainItemCount            []int16 `bns:"draw-cost-main-item-count;repeat:4;min:-32768;max:32767;default:0" json:"draw-cost-main-item-count" xml:"draw-cost-main-item-count,attr"`
	DrawCostSubItem1                 []string `bns:"draw-cost-sub-item-1;repeat:6;max:0" json:"draw-cost-sub-item-1" xml:"draw-cost-sub-item-1,attr"`
	DrawCostSubItemCount1            []int16 `bns:"draw-cost-sub-item-count-1;repeat:6;min:-32768;max:32767;default:0" json:"draw-cost-sub-item-count-1" xml:"draw-cost-sub-item-count-1,attr"`
	DrawCostSubItem2                 []string `bns:"draw-cost-sub-item-2;repeat:6;max:0" json:"draw-cost-sub-item-2" xml:"draw-cost-sub-item-2,attr"`
	DrawCostSubItemCount2            []int16 `bns:"draw-cost-sub-item-count-2;repeat:6;min:-32768;max:32767;default:0" json:"draw-cost-sub-item-count-2" xml:"draw-cost-sub-item-count-2,attr"`
	DrawCostSubItem3                 []string `bns:"draw-cost-sub-item-3;repeat:6;max:0" json:"draw-cost-sub-item-3" xml:"draw-cost-sub-item-3,attr"`
	DrawCostSubItemCount3            []int16 `bns:"draw-cost-sub-item-count-3;repeat:6;min:-32768;max:32767;default:0" json:"draw-cost-sub-item-count-3" xml:"draw-cost-sub-item-count-3,attr"`
	DrawCostSubItem4                 []string `bns:"draw-cost-sub-item-4;repeat:6;max:0" json:"draw-cost-sub-item-4" xml:"draw-cost-sub-item-4,attr"`
	DrawCostSubItemCount4            []int16 `bns:"draw-cost-sub-item-count-4;repeat:6;min:-32768;max:32767;default:0" json:"draw-cost-sub-item-count-4" xml:"draw-cost-sub-item-count-4,attr"`
}

// 指定表名
func (ItemRandomOptionGroup) TableName() string {
	return "ItemRandomOptionGroupData.xml"
}

// 指定版本
func (ItemRandomOptionGroup) TableVersion() string {
	return "9.0"
}


// ItemRandomOptionGroupPublisher 枚举类型定义
type ItemRandomOptionGroupPublisher string

const (
	ItemRandomOptionGroupPublisher_NONE ItemRandomOptionGroupPublisher = "NONE"
	ItemRandomOptionGroupPublisher_NCK ItemRandomOptionGroupPublisher = "NCK"
	ItemRandomOptionGroupPublisher_NCA ItemRandomOptionGroupPublisher = "NCA"
	ItemRandomOptionGroupPublisher_NCJ ItemRandomOptionGroupPublisher = "NCJ"
	ItemRandomOptionGroupPublisher_NCT ItemRandomOptionGroupPublisher = "NCT"
	ItemRandomOptionGroupPublisher_INV ItemRandomOptionGroupPublisher = "INV"
	ItemRandomOptionGroupPublisher_TX ItemRandomOptionGroupPublisher = "TX"
	ItemRandomOptionGroupPublisher_NCK_NEO_GOLD ItemRandomOptionGroupPublisher = "NCK_NEO_GOLD"
)

func (t *ItemRandomOptionGroupPublisher) UnmarshalText(text []byte) error {
	*t = ItemRandomOptionGroupPublisher(string(text))
	return nil
}

