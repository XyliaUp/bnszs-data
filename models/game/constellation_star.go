package game

import (
	"bnszs-data/models"
)

// ConstellationStar 模型
type ConstellationStar struct {
	models.Record
	Id                       int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	Alias                    string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name                     string `bns:"name;required:true;max:0" json:"name" xml:"name,attr"`
	Description              string `bns:"description;max:0" json:"description" xml:"description,attr"`
	Constellation            string `bns:"constellation;required:true;max:0" json:"constellation" xml:"constellation,attr"`
	StarType                 int8 `bns:"star-type;max:1;default:0" json:"star-type" xml:"star-type,attr"`
	Order                    int8 `bns:"order;required:true;min:1;max:127" json:"order" xml:"order,attr"`
	RequiredPcLevel          int8 `bns:"required-pc-level;max:127;default:0" json:"required-pc-level" xml:"required-pc-level,attr"`
	RequiredPcMasteryLevel   int8 `bns:"required-pc-mastery-level;max:127;default:0" json:"required-pc-mastery-level" xml:"required-pc-mastery-level,attr"`
	RequiredQuest            string `bns:"required-quest;max:0" json:"required-quest" xml:"required-quest,attr"`
	RequiredAchievementId    int16 `bns:"required-achievement-id;max:32767;default:0" json:"required-achievement-id" xml:"required-achievement-id,attr"`
	RequiredAchievementStep  int16 `bns:"required-achievement-step;max:32767;default:0" json:"required-achievement-step" xml:"required-achievement-step,attr"`
	ActivateProbability      int16 `bns:"activate-probability;max:10000;default:0" json:"activate-probability" xml:"activate-probability,attr"`
	ActivateCostMoney        int32 `bns:"activate-cost-money;default:0" json:"activate-cost-money" xml:"activate-cost-money,attr"`
	ActivateCostItem         []string `bns:"activate-cost-item;repeat:6;max:0" json:"activate-cost-item" xml:"activate-cost-item,attr"`
	ActivateCostItemCount    []int16 `bns:"activate-cost-item-count;repeat:6;max:32767;default:0" json:"activate-cost-item-count" xml:"activate-cost-item-count,attr"`
	DrawEnable               bool `bns:"draw-enable;max:0;default:true" json:"draw-enable" xml:"draw-enable,attr"`
	DrawOptionCostMoney      int32 `bns:"draw-option-cost-money;default:0" json:"draw-option-cost-money" xml:"draw-option-cost-money,attr"`
	DrawOptionCostItem       []string `bns:"draw-option-cost-item;repeat:6;max:0" json:"draw-option-cost-item" xml:"draw-option-cost-item,attr"`
	DrawOptionCostItemCount  []int16 `bns:"draw-option-cost-item-count;repeat:6;max:32767;default:0" json:"draw-option-cost-item-count" xml:"draw-option-cost-item-count,attr"`
	OptionSelectCount        int8 `bns:"option-select-count;max:3;default:0" json:"option-select-count" xml:"option-select-count,attr"`
	Option                   []string `bns:"option;repeat:50;max:0" json:"option" xml:"option,attr"`
	OptionWeight             []int16 `bns:"option-weight;repeat:50;max:30000;default:0" json:"option-weight" xml:"option-weight,attr"`
	OptionWeightTotal        int32 `bns:"option-weight-total;min:-2147483647;default:0" json:"option-weight-total" xml:"option-weight-total,attr"`
}

// 指定表名
func (ConstellationStar) TableName() string {
	return "ConstellationStarData.xml"
}

// 指定版本
func (ConstellationStar) TableVersion() string {
	return "2.3"
}

