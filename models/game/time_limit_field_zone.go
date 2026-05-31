package game

import (
	"bnszs-data/models"
)

// TimeLimitFieldZone 模型
type TimeLimitFieldZone struct {
	models.Record
	Alias                    string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone                     int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	TimeLimitQuota           string `bns:"time-limit-quota;required:true;max:0" json:"time-limit-quota" xml:"time-limit-quota,attr"`
	Group                    string `bns:"group;max:0" json:"group" xml:"group,attr"`
	RequiredLevel            int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel     int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredCost             string `bns:"required-cost;max:0" json:"required-cost" xml:"required-cost,attr"`
	TimeLimitFieldZoneName2  string `bns:"time-limit-field-zone-name2;max:0" json:"time-limit-field-zone-name2" xml:"time-limit-field-zone-name2,attr"`
	TimeLimitFieldZoneDesc   string `bns:"time-limit-field-zone-desc;max:0" json:"time-limit-field-zone-desc" xml:"time-limit-field-zone-desc,attr"`
	TimeLimitFieldZoneDesc2  string `bns:"time-limit-field-zone-desc2;max:0" json:"time-limit-field-zone-desc2" xml:"time-limit-field-zone-desc2,attr"`
	UiTextGrade              int8 `bns:"ui-text-grade;min:-128;max:8;default:0" json:"ui-text-grade" xml:"ui-text-grade,attr"`
	RewardSummary            string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	RecommendAlias           string `bns:"recommend-alias;max:0" json:"recommend-alias" xml:"recommend-alias,attr"`
	RecommendAttackPower     int16 `bns:"recommend-attack-power;max:9999;default:0" json:"recommend-attack-power" xml:"recommend-attack-power,attr"`
	EntranceType             TimeLimitFieldZoneEntranceType `bns:"entrance-type;max:0;default:default" json:"entrance-type" xml:"entrance-type,attr"`
}

// 指定表名
func (TimeLimitFieldZone) TableName() string {
	return "TimeLimitFieldZoneData.xml"
}

// 指定版本
func (TimeLimitFieldZone) TableVersion() string {
	return "1.0"
}


// TimeLimitFieldZoneEntranceType 枚举类型定义
type TimeLimitFieldZoneEntranceType string

const (
	TimeLimitFieldZoneEntranceType_DEFAULT TimeLimitFieldZoneEntranceType = "default"
	TimeLimitFieldZoneEntranceType_PUBLIC_RAID3 TimeLimitFieldZoneEntranceType = "public-raid3"
)

func (t *TimeLimitFieldZoneEntranceType) UnmarshalText(text []byte) error {
	*t = TimeLimitFieldZoneEntranceType(string(text))
	return nil
}

