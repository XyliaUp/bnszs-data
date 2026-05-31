package game

import (
	"bnszs-data/models"
)

// Itemgrowth 模型
type Itemgrowth struct {
	models.Record
	Id                                           int32 `bns:"id;key:true;required:true;min:1;max:100000" json:"id" xml:"id,attr"`
	Level                                        int8 `bns:"level;key:true;required:true;min:1;max:26" json:"level" xml:"level,attr"`
	Exp                                          int32 `bns:"exp;required:true;max:30000" json:"exp" xml:"exp,attr"`
	REnchantTrialCount                           int8 `bns:"r-enchant-trial-count;min:1;max:3;default:3" json:"r-enchant-trial-count" xml:"r-enchant-trial-count,attr"`
	REnchantPoint                                int16 `bns:"r-enchant-point;max:10000;default:0" json:"r-enchant-point" xml:"r-enchant-point,attr"`
	REnchantCrackPercent                         int16 `bns:"r-enchant-crack-percent;max:1000;default:0" json:"r-enchant-crack-percent" xml:"r-enchant-crack-percent,attr"`
	REnchantDestroyPercent                       int16 `bns:"r-enchant-destroy-percent;max:1000;default:0" json:"r-enchant-destroy-percent" xml:"r-enchant-destroy-percent,attr"`
	REnchantBrokenPercent                        int16 `bns:"r-enchant-broken-percent;max:1000;default:0" json:"r-enchant-broken-percent" xml:"r-enchant-broken-percent,attr"`
	REnchantResetEnable                          bool `bns:"r-enchant-reset-enable;max:0;default:y" json:"r-enchant-reset-enable" xml:"r-enchant-reset-enable,attr"`
	REnchantCostGroup1                           []string `bns:"r-enchant-cost-group-1;repeat:3;max:0" json:"r-enchant-cost-group-1" xml:"r-enchant-cost-group-1,attr"`
	REnchantCostGroup2                           []string `bns:"r-enchant-cost-group-2;repeat:3;max:0" json:"r-enchant-cost-group-2" xml:"r-enchant-cost-group-2,attr"`
	REnchantCostGroup3                           []string `bns:"r-enchant-cost-group-3;repeat:3;max:0" json:"r-enchant-cost-group-3" xml:"r-enchant-cost-group-3,attr"`
	REnchantRestoreCostGroup                     []string `bns:"r-enchant-restore-cost-group;repeat:4;max:0" json:"r-enchant-restore-cost-group" xml:"r-enchant-restore-cost-group,attr"`
	REnchantRestorePercent                       []int16 `bns:"r-enchant-restore-percent;repeat:4;min:-32768;max:10000;default:0" json:"r-enchant-restore-percent" xml:"r-enchant-restore-percent,attr"`
	REnchantRestoreEquivalentCalibrationPercent  int16 `bns:"r-enchant-restore-equivalent-calibration-percent;max:1000;default:100" json:"r-enchant-restore-equivalent-calibration-percent" xml:"r-enchant-restore-equivalent-calibration-percent,attr"`
	REnchantRestoreLesserCalibrationPercent      int16 `bns:"r-enchant-restore-lesser-calibration-percent;max:1000;default:0" json:"r-enchant-restore-lesser-calibration-percent" xml:"r-enchant-restore-lesser-calibration-percent,attr"`
}

// 指定表名
func (Itemgrowth) TableName() string {
	return "ItemgrowthData.xml"
}

// 指定版本
func (Itemgrowth) TableVersion() string {
	return "0.5"
}

