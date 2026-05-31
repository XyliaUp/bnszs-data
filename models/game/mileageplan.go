package game

import (
	"bnszs-data/models"
)

// Mileageplan 模型
type Mileageplan struct {
	models.Record
	MileagePlanId      int16 `bns:"mileage-plan-id;key:true;required:true;min:-32768;max:32767" json:"mileage-plan-id" xml:"mileage-plan-id,attr"`
	Usable             bool `bns:"usable;max:0;default:y" json:"usable" xml:"usable,attr"`
	Gemstone           string `bns:"gemstone;required:true;max:0" json:"gemstone" xml:"gemstone,attr"`
	GemstoneAmount     int16 `bns:"gemstone-amount;min:1;max:32767;default:10" json:"gemstone-amount" xml:"gemstone-amount,attr"`
	Abrasive           string `bns:"abrasive;required:true;max:0" json:"abrasive" xml:"abrasive,attr"`
	AbrasiveAmount     int16 `bns:"abrasive-amount;min:1;max:1;default:1" json:"abrasive-amount" xml:"abrasive-amount,attr"`
	BaseMileage        int32 `bns:"base-mileage;max:2000000000;default:0" json:"base-mileage" xml:"base-mileage,attr"`
	BonusMileageMin    int16 `bns:"bonus-mileage-min;max:32000;default:0" json:"bonus-mileage-min" xml:"bonus-mileage-min,attr"`
	BonusMileageMax    int16 `bns:"bonus-mileage-max;max:32000;default:0" json:"bonus-mileage-max" xml:"bonus-mileage-max,attr"`
	BonusMileageScale  int16 `bns:"bonus-mileage-scale;min:1;max:10000;default:1" json:"bonus-mileage-scale" xml:"bonus-mileage-scale,attr"`
}

// 指定表名
func (Mileageplan) TableName() string {
	return "MileageplanData.xml"
}

// 指定版本
func (Mileageplan) TableVersion() string {
	return "0.1"
}

