package game

import (
	"bnszs-data/models"
)

// AcquireRoute 模型
type AcquireRoute struct {
	models.Record
	Alias      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Category   AcquireRouteCategory `bns:"category;required:true;max:0" json:"category" xml:"category,attr"`
	RouteText  []string `bns:"route-text;repeat:5;max:0" json:"route-text" xml:"route-text,attr"`
	RouteRef   []string `bns:"route-ref;repeat:5;max:0" json:"route-ref" xml:"route-ref,attr"`
}

// 指定表名
func (AcquireRoute) TableName() string {
	return "AcquireRouteData.xml"
}

// 指定版本
func (AcquireRoute) TableVersion() string {
	return "0.1"
}


// AcquireRouteCategory 枚举类型定义
type AcquireRouteCategory string

const (
	AcquireRouteCategory_NONE AcquireRouteCategory = "None"
	AcquireRouteCategory_NORMALQUEST AcquireRouteCategory = "NormalQuest"
	AcquireRouteCategory_FACTIONQUEST AcquireRouteCategory = "FactionQuest"
	AcquireRouteCategory_EPICQUEST AcquireRouteCategory = "EpicQuest"
	AcquireRouteCategory_JOBQUEST AcquireRouteCategory = "JobQuest"
	AcquireRouteCategory_NORMALDAILYQUEST AcquireRouteCategory = "NormalDailyQuest"
	AcquireRouteCategory_NORMALWEEKLYQUEST AcquireRouteCategory = "NormalWeeklyQuest"
	AcquireRouteCategory_FACTIONDAILYQUEST AcquireRouteCategory = "FactionDailyQuest"
	AcquireRouteCategory_FACTIONWEEKLYQUEST AcquireRouteCategory = "FactionWeeklyQuest"
	AcquireRouteCategory_ATTRACTIONQUEST AcquireRouteCategory = "AttractionQuest"
	AcquireRouteCategory_PRODUCTION AcquireRouteCategory = "Production"
	AcquireRouteCategory_GUILDCRAFT AcquireRouteCategory = "GuildCraft"
	AcquireRouteCategory_PIECETRANSFORM AcquireRouteCategory = "PieceTransform"
	AcquireRouteCategory_MYSTERIOUSSTORE AcquireRouteCategory = "MysteriousStore"
	AcquireRouteCategory_DUELBOTCHALLENGE AcquireRouteCategory = "DuelBotChallenge"
	AcquireRouteCategory_SPECIALTRANSFORM AcquireRouteCategory = "SpecialTransform"
	AcquireRouteCategory_WEAPONGEMTRANSFORM AcquireRouteCategory = "WeaponGemTransform"
	AcquireRouteCategory_MATERIALTRANSFORM AcquireRouteCategory = "MaterialTransform"
	AcquireRouteCategory_COSTUMETRANSFORM AcquireRouteCategory = "CostumeTransform"
	AcquireRouteCategory_PETLEGENDTRANSFORM AcquireRouteCategory = "PetLegendTransform"
	AcquireRouteCategory_CHALLENGETODAY AcquireRouteCategory = "ChallengeToday"
	AcquireRouteCategory_FIELDSTORE AcquireRouteCategory = "FieldStore"
	AcquireRouteCategory_ATTRACTIONSTORE AcquireRouteCategory = "AttractionStore"
	AcquireRouteCategory_DUNGEONSTORE AcquireRouteCategory = "DungeonStore"
	AcquireRouteCategory_STORE AcquireRouteCategory = "Store"
	AcquireRouteCategory_REFINERENV AcquireRouteCategory = "RefinerEnv"
	AcquireRouteCategory_FIELDENV AcquireRouteCategory = "FieldEnv"
	AcquireRouteCategory_RANKINGREWARD AcquireRouteCategory = "RankingReward"
	AcquireRouteCategory_FIELDNPC AcquireRouteCategory = "FieldNpc"
	AcquireRouteCategory_DUNGEONNPC AcquireRouteCategory = "DungeonNpc"
	AcquireRouteCategory_RAIDNPC AcquireRouteCategory = "RaidNpc"
	AcquireRouteCategory_LEGENDARYBOX AcquireRouteCategory = "LegendaryBox"
	AcquireRouteCategory_DEDUCTION_ATTRACTION AcquireRouteCategory = "Deduction_Attraction"
	AcquireRouteCategory_DEDUCTION_DUNGEON AcquireRouteCategory = "Deduction_Dungeon"
	AcquireRouteCategory_DEDUCTION_FIELD AcquireRouteCategory = "Deduction_Field"
	AcquireRouteCategory_DEDUCTION_WORLDMAP AcquireRouteCategory = "Deduction_Worldmap"
)

func (t *AcquireRouteCategory) UnmarshalText(text []byte) error {
	*t = AcquireRouteCategory(string(text))
	return nil
}

