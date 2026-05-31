package game

import (
	"bnszs-data/models"
)

// SmartDropReward 模型
type SmartDropReward struct {
	models.Record
	Id                     int64 `bns:"id;key:true;required:true;min:-9223372036854775807;max:9223372036854775807" json:"id" xml:"id,attr"`
	Alias                  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher              SmartDropRewardPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	Item                   []string `bns:"item;repeat:100;max:0" json:"item" xml:"item,attr"`
	ItemTotalCount         int8 `bns:"item-total-count;min:-128;max:127;default:0" json:"item-total-count" xml:"item-total-count,attr"`
	CommonPouchDropRate    int16 `bns:"common-pouch-drop-rate;max:100;default:0" json:"common-pouch-drop-rate" xml:"common-pouch-drop-rate,attr"`
	PersonalPouchDropRate  int16 `bns:"personal-pouch-drop-rate;max:100;default:0" json:"personal-pouch-drop-rate" xml:"personal-pouch-drop-rate,attr"`
	UseJobSpecialization   bool `bns:"use-job-specialization;max:0;default:n" json:"use-job-specialization" xml:"use-job-specialization,attr"`
}

// 指定表名
func (SmartDropReward) TableName() string {
	return "SmartDropRewardData.xml"
}

// 指定版本
func (SmartDropReward) TableVersion() string {
	return "3.1"
}


// SmartDropRewardPublisher 枚举类型定义
type SmartDropRewardPublisher string

const (
	SmartDropRewardPublisher_NONE SmartDropRewardPublisher = "NONE"
	SmartDropRewardPublisher_NCK SmartDropRewardPublisher = "NCK"
	SmartDropRewardPublisher_NCA SmartDropRewardPublisher = "NCA"
	SmartDropRewardPublisher_NCJ SmartDropRewardPublisher = "NCJ"
	SmartDropRewardPublisher_NCT SmartDropRewardPublisher = "NCT"
	SmartDropRewardPublisher_INV SmartDropRewardPublisher = "INV"
	SmartDropRewardPublisher_TX SmartDropRewardPublisher = "TX"
	SmartDropRewardPublisher_NCK_NEO_GOLD SmartDropRewardPublisher = "NCK_NEO_GOLD"
)

func (t *SmartDropRewardPublisher) UnmarshalText(text []byte) error {
	*t = SmartDropRewardPublisher(string(text))
	return nil
}

