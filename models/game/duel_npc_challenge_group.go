package game

import (
	"bnszs-data/models"
)

// DuelNpcChallengeGroup 模型
type DuelNpcChallengeGroup struct {
	models.Record
	Alias                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	DuelNpcKismetName          string `bns:"duel-npc-kismet-name;max:50" json:"duel-npc-kismet-name" xml:"duel-npc-kismet-name,attr"`
	StageInitRewardItem        []string `bns:"stage-init-reward-item;repeat:10;max:0" json:"stage-init-reward-item" xml:"stage-init-reward-item,attr"`
	StageInitRewardItemCount   []int16 `bns:"stage-init-reward-item-count;repeat:10;min:-32768;max:32767;default:0" json:"stage-init-reward-item-count" xml:"stage-init-reward-item-count,attr"`
	Feedback                   string `bns:"feedback;max:0" json:"feedback" xml:"feedback,attr"`
	NpcPortraitImage           string `bns:"npc-portrait-image;max:256" json:"npc-portrait-image" xml:"npc-portrait-image,attr"`
	ChangeFloorPpvKismetName   string `bns:"change-floor-ppv-kismet-name;max:50" json:"change-floor-ppv-kismet-name" xml:"change-floor-ppv-kismet-name,attr"`
	ComboboxFloorIconImageset  string `bns:"combobox-floor-icon-imageset;max:256" json:"combobox-floor-icon-imageset" xml:"combobox-floor-icon-imageset,attr"`
	FatigabilityConsumeAmount  int32 `bns:"fatigability-consume-amount;min:-2147483647;default:0" json:"fatigability-consume-amount" xml:"fatigability-consume-amount,attr"`
}

// 指定表名
func (DuelNpcChallengeGroup) TableName() string {
	return "DuelNpcChallengeGroupData.xml"
}

// 指定版本
func (DuelNpcChallengeGroup) TableVersion() string {
	return "2.0"
}

