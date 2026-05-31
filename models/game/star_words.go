package game

import (
	"bnszs-data/models"
)

// StarWords 模型
type StarWords struct {
	models.Record
	Id                                  int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	StarStoneSlot                       []string `bns:"star-stone-slot;repeat:8;max:0" json:"star-stone-slot" xml:"star-stone-slot,attr"`
	StarStoneSlotTotalCount             int32 `bns:"star-stone-slot-total-count;max:8;default:0" json:"star-stone-slot-total-count" xml:"star-stone-slot-total-count,attr"`
	Name2                               []string `bns:"name2;repeat:10;max:0" json:"name2" xml:"name2,attr"`
	StarWordsDesc                       []string `bns:"star-words-desc;repeat:10;max:0" json:"star-words-desc" xml:"star-words-desc,attr"`
	StarWordsConditionEvent             []string `bns:"star-words-condition-event;repeat:60;max:0" json:"star-words-condition-event" xml:"star-words-condition-event,attr"`
	StarWordsConditionEventWeight       []int16 `bns:"star-words-condition-event-weight;repeat:60;max:10000;default:0" json:"star-words-condition-event-weight" xml:"star-words-condition-event-weight,attr"`
	StarWordsConditionEventWeightTotal  int32 `bns:"star-words-condition-event-weight-total;max:10000;default:0" json:"star-words-condition-event-weight-total" xml:"star-words-condition-event-weight-total,attr"`
	StarWordsConditionEventDesc         []string `bns:"star-words-condition-event-desc;repeat:20;max:100" json:"star-words-condition-event-desc" xml:"star-words-condition-event-desc,attr"`
	ReturnDrawCostGroup                 string `bns:"return-draw-cost-group;max:0" json:"return-draw-cost-group" xml:"return-draw-cost-group,attr"`
}

// 指定表名
func (StarWords) TableName() string {
	return "StarWordsData.xml"
}

// 指定版本
func (StarWords) TableVersion() string {
	return "4.4"
}

