package game

import (
	"bnszs-data/models"
)

// BoastEvent 模型
type BoastEvent struct {
	models.Record
	Id                                   int16 `bns:"id;key:true;required:true;min:1;max:30000" json:"id" xml:"id,attr"`
	Alias                                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Broadcast                            BoastEventBroadcast `bns:"broadcast;required:true;max:0" json:"broadcast" xml:"broadcast,attr"`
	BoastEventTransformItem              BoastEventTransformItem `bns:"transform-item" json:"transform-item" xml:"transform-item"`
	BoastEventTransformItemConvert       BoastEventTransformItemConvert `bns:"transform-item-convert" json:"transform-item-convert" xml:"transform-item-convert"`
	BoastEventBuyRandomStoreItem         BoastEventBuyRandomStoreItem `bns:"buy-random-store-item" json:"buy-random-store-item" xml:"buy-random-store-item"`
	BoastEventAcquireItemReward          BoastEventAcquireItemReward `bns:"acquire-item-reward" json:"acquire-item-reward" xml:"acquire-item-reward"`
	BoastEventAwakeningItem              BoastEventAwakeningItem `bns:"awakening-item" json:"awakening-item" xml:"awakening-item"`
	BoastEventCompleteAchievement        BoastEventCompleteAchievement `bns:"complete-achievement" json:"complete-achievement" xml:"complete-achievement"`
	BoastEventAcquireEnvReward           BoastEventAcquireEnvReward `bns:"acquire-env-reward" json:"acquire-env-reward" xml:"acquire-env-reward"`
	BoastEventAcquireNpcReward           BoastEventAcquireNpcReward `bns:"acquire-npc-reward" json:"acquire-npc-reward" xml:"acquire-npc-reward"`
	BoastEventGrowthItem                 BoastEventGrowthItem `bns:"growth-item" json:"growth-item" xml:"growth-item"`
	BoastEventProcessItemFusion          BoastEventProcessItemFusion `bns:"process-item-fusion" json:"process-item-fusion" xml:"process-item-fusion"`
	BoastEventTreasureboardSeasonReward  BoastEventTreasureboardSeasonReward `bns:"treasureboard-season-reward" json:"treasureboard-season-reward" xml:"treasureboard-season-reward"`
	BoastEventTreasureboardReward        BoastEventTreasureboardReward `bns:"treasureboard-reward" json:"treasureboard-reward" xml:"treasureboard-reward"`
	BoastEventImproveItem                BoastEventImproveItem `bns:"improve-item" json:"improve-item" xml:"improve-item"`
}

// 指定表名
func (BoastEvent) TableName() string {
	return "BoastEventData.xml"
}

// 指定版本
func (BoastEvent) TableVersion() string {
	return "5.0"
}


// BoastEventBroadcast 枚举类型定义
type BoastEventBroadcast string

const (
	BoastEventBroadcast_GUILD BoastEventBroadcast = "guild"
	BoastEventBroadcast_WORLD BoastEventBroadcast = "world"
)

func (t *BoastEventBroadcast) UnmarshalText(text []byte) error {
	*t = BoastEventBroadcast(string(text))
	return nil
}


// BoastEventTransformItem 子结构
type BoastEventTransformItem struct {
	BoastFromRecipe  string `bns:"boast-from-recipe;required:true;max:0" json:"boast-from-recipe" xml:"boast-from-recipe,attr"`
	BoastItem        string `bns:"boast-item;required:true;max:0" json:"boast-item" xml:"boast-item,attr"`
}

// BoastEventTransformItemConvert 子结构
type BoastEventTransformItemConvert struct {
	BoastFromRecipe  string `bns:"boast-from-recipe;required:true;max:0" json:"boast-from-recipe" xml:"boast-from-recipe,attr"`
	BoastItem        string `bns:"boast-item;required:true;max:0" json:"boast-item" xml:"boast-item,attr"`
}

// BoastEventBuyRandomStoreItem 子结构
type BoastEventBuyRandomStoreItem struct {
	BoastFromRandomStore  string `bns:"boast-from-random-store;required:true;max:0" json:"boast-from-random-store" xml:"boast-from-random-store,attr"`
	BoastItem             string `bns:"boast-item;required:true;max:0" json:"boast-item" xml:"boast-item,attr"`
}

// BoastEventAcquireItemReward 子结构
type BoastEventAcquireItemReward struct {
	BoastFromDecomposedItem  string `bns:"boast-from-decomposed-item;required:true;max:0" json:"boast-from-decomposed-item" xml:"boast-from-decomposed-item,attr"`
	BoastItem                string `bns:"boast-item;required:true;max:0" json:"boast-item" xml:"boast-item,attr"`
}

// BoastEventAwakeningItem 子结构
type BoastEventAwakeningItem struct {
	BoastItem  string `bns:"boast-item;required:true;max:0" json:"boast-item" xml:"boast-item,attr"`
}

// BoastEventCompleteAchievement 子结构
type BoastEventCompleteAchievement struct {
	BoastAchievement  string `bns:"boast-achievement;required:true;max:0" json:"boast-achievement" xml:"boast-achievement,attr"`
}

// BoastEventAcquireEnvReward 子结构
type BoastEventAcquireEnvReward struct {
	BoastFromEnv  string `bns:"boast-from-env;required:true;max:0" json:"boast-from-env" xml:"boast-from-env,attr"`
	BoastItem     string `bns:"boast-item;required:true;max:0" json:"boast-item" xml:"boast-item,attr"`
}

// BoastEventAcquireNpcReward 子结构
type BoastEventAcquireNpcReward struct {
	BoastItem  string `bns:"boast-item;required:true;max:0" json:"boast-item" xml:"boast-item,attr"`
}

// BoastEventGrowthItem 子结构
type BoastEventGrowthItem struct {
	ItemGrade  int8 `bns:"item-grade;min:1;max:9;default:2" json:"item-grade" xml:"item-grade,attr"`
}

// BoastEventProcessItemFusion 子结构
type BoastEventProcessItemFusion struct {
	ItemGrade  int8 `bns:"item-grade;min:1;max:9;default:2" json:"item-grade" xml:"item-grade,attr"`
}

// BoastEventTreasureboardSeasonReward 子结构
type BoastEventTreasureboardSeasonReward struct {
	BoastItem  string `bns:"boast-item;required:true;max:0" json:"boast-item" xml:"boast-item,attr"`
}

// BoastEventTreasureboardReward 子结构
type BoastEventTreasureboardReward struct {
	BoastItem  string `bns:"boast-item;required:true;max:0" json:"boast-item" xml:"boast-item,attr"`
}

// BoastEventImproveItem 子结构
type BoastEventImproveItem struct {
	ImproveId     int32 `bns:"improve-id;required:true;min:-2147483647" json:"improve-id" xml:"improve-id,attr"`
	ImproveLevel  int8 `bns:"improve-level;required:true;min:-128;max:127" json:"improve-level" xml:"improve-level,attr"`
	OpType        BoastEventImproveItemOpType `bns:"op-type;max:0;default:equal" json:"op-type" xml:"op-type,attr"`
}

// BoastEventImproveItemOpType 枚举类型定义
type BoastEventImproveItemOpType string

const (
	BoastEventImproveItemOpType_OR_MORE BoastEventImproveItemOpType = "or-more"
	BoastEventImproveItemOpType_EQUAL BoastEventImproveItemOpType = "equal"
)

func (t *BoastEventImproveItemOpType) UnmarshalText(text []byte) error {
	*t = BoastEventImproveItemOpType(string(text))
	return nil
}

