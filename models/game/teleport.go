package game

import (
	"bnszs-data/models"
)

// Teleport 模型
type Teleport struct {
	models.Record
	Id                         int16 `bns:"id;key:true;required:true;min:1;max:10000" json:"id" xml:"id,attr"`
	Alias                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Retired                    bool `bns:"retired;max:0;default:n" json:"retired" xml:"retired,attr"`
	Name2                      string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	TeleportPosition           string `bns:"teleport-position;max:0" json:"teleport-position" xml:"teleport-position,attr"`
	DistanceFromStartTeleport  models.Distance `bns:"distance-from-start-teleport;min:-32768;max:32767;default:0" json:"distance-from-start-teleport" xml:"distance-from-start-teleport,attr"`
	PricePercent               int32 `bns:"price-percent;max:1000000;default:0" json:"price-percent" xml:"price-percent,attr"`
	Description2               string `bns:"description2;max:0" json:"description2" xml:"description2,attr"`
	ActivatedFaction           string `bns:"activated-faction;max:0" json:"activated-faction" xml:"activated-faction,attr"`
	JoinedFaction              bool `bns:"joined-faction;max:0;default:n" json:"joined-faction" xml:"joined-faction,attr"`
	RequiredPcLevel            int8 `bns:"required-pc-level;max:127;default:0" json:"required-pc-level" xml:"required-pc-level,attr"`
	RequiredPcMasteryLevel     int8 `bns:"required-pc-mastery-level;max:100;default:0" json:"required-pc-mastery-level" xml:"required-pc-mastery-level,attr"`
	RequiredFactionLevel       int8 `bns:"required-faction-level;max:127;default:0" json:"required-faction-level" xml:"required-faction-level,attr"`
	UiPrecedingQuest           string `bns:"ui-preceding-quest;max:0" json:"ui-preceding-quest" xml:"ui-preceding-quest,attr"`
	RequiredQuest              string `bns:"required-quest;max:0" json:"required-quest" xml:"required-quest,attr"`
	Capital                    bool `bns:"capital;max:0;default:n" json:"capital" xml:"capital,attr"`
	TeleportCostType           TeleportTeleportCostType `bns:"teleport-cost-type;max:0;default:teleport" json:"teleport-cost-type" xml:"teleport-cost-type,attr"`
	PartyChatChannel           string `bns:"party-chat-channel;max:0" json:"party-chat-channel" xml:"party-chat-channel,attr"`
}

// 指定表名
func (Teleport) TableName() string {
	return "TeleportData.xml"
}

// 指定版本
func (Teleport) TableVersion() string {
	return "1.2"
}


// TeleportTeleportCostType 枚举类型定义
type TeleportTeleportCostType string

const (
	TeleportTeleportCostType_TELEPORT TeleportTeleportCostType = "teleport"
	TeleportTeleportCostType_PARTY_CAMP TeleportTeleportCostType = "party-camp"
)

func (t *TeleportTeleportCostType) UnmarshalText(text []byte) error {
	*t = TeleportTeleportCostType(string(text))
	return nil
}

