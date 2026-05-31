package game

import (
	"bnszs-data/models"
)

// Npctalkmessage 模型
type Npctalkmessage struct {
	models.Record
	Alias                                    string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name2                                    string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	RequiredFaction                          string `bns:"required-faction;max:0" json:"required-faction" xml:"required-faction,attr"`
	RequiredCompleteQuest                    string `bns:"required-complete-quest;max:0" json:"required-complete-quest" xml:"required-complete-quest,attr"`
	StepText                                 []string `bns:"step-text;repeat:30;max:0" json:"step-text" xml:"step-text,attr"`
	StepSubtext                              []string `bns:"step-subtext;repeat:30;max:0" json:"step-subtext" xml:"step-subtext,attr"`
	StepNext                                 []string `bns:"step-next;repeat:30;max:0" json:"step-next" xml:"step-next,attr"`
	StepKismet                               []string `bns:"step-kismet;repeat:30;max:50" json:"step-kismet" xml:"step-kismet,attr"`
	StepCinematic                            []string `bns:"step-cinematic;repeat:30;max:0" json:"step-cinematic" xml:"step-cinematic,attr"`
	StepShow                                 []string `bns:"step-show;repeat:30;max:256" json:"step-show" xml:"step-show,attr"`
	StepCameraShow                           []string `bns:"step-camera-show;repeat:30;max:256" json:"step-camera-show" xml:"step-camera-show,attr"`
	FunctionStep                             int8 `bns:"function-step;min:-128;max:127;default:0" json:"function-step" xml:"function-step,attr"`
	EndTalkSocial                            string `bns:"end-talk-social;max:0" json:"end-talk-social" xml:"end-talk-social,attr"`
	EndTalkSound                             string `bns:"end-talk-sound;max:70" json:"end-talk-sound" xml:"end-talk-sound,attr"`
	NpctalkmessageBranch                     NpctalkmessageBranch `bns:"branch" json:"branch" xml:"branch"`
	NpctalkmessageQuestmessage               NpctalkmessageQuestmessage `bns:"questmessage" json:"questmessage" xml:"questmessage"`
	NpctalkmessageTeleport                   NpctalkmessageTeleport `bns:"teleport" json:"teleport" xml:"teleport"`
	NpctalkmessageCraft                      NpctalkmessageCraft `bns:"craft" json:"craft" xml:"craft"`
	NpctalkmessageFactionCoinExchange        NpctalkmessageFactionCoinExchange `bns:"faction-coin-exchange" json:"faction-coin-exchange" xml:"faction-coin-exchange"`
	NpctalkmessageStore                      NpctalkmessageStore `bns:"store" json:"store" xml:"store"`
	NpctalkmessageWarehouse                  NpctalkmessageWarehouse `bns:"warehouse" json:"warehouse" xml:"warehouse"`
	NpctalkmessageAuction                    NpctalkmessageAuction `bns:"auction" json:"auction" xml:"auction"`
	NpctalkmessageDelivery                   NpctalkmessageDelivery `bns:"delivery" json:"delivery" xml:"delivery"`
	NpctalkmessageMakeSummoned               NpctalkmessageMakeSummoned `bns:"make-summoned" json:"make-summoned" xml:"make-summoned"`
	NpctalkmessageSummonedBeautyShop         NpctalkmessageSummonedBeautyShop `bns:"summoned-beauty-shop" json:"summoned-beauty-shop" xml:"summoned-beauty-shop"`
	NpctalkmessageSummonedNameChange         NpctalkmessageSummonedNameChange `bns:"summoned-name-change" json:"summoned-name-change" xml:"summoned-name-change"`
	NpctalkmessageCreateGuild                NpctalkmessageCreateGuild `bns:"create-guild" json:"create-guild" xml:"create-guild"`
	NpctalkmessageJoinFaction                NpctalkmessageJoinFaction `bns:"join-faction" json:"join-faction" xml:"join-faction"`
	NpctalkmessageTransferFaction            NpctalkmessageTransferFaction `bns:"transfer-faction" json:"transfer-faction" xml:"transfer-faction"`
	NpctalkmessageContributeGuildReputation  NpctalkmessageContributeGuildReputation `bns:"contribute-guild-reputation" json:"contribute-guild-reputation" xml:"contribute-guild-reputation"`
	NpctalkmessageDungeonProgress            NpctalkmessageDungeonProgress `bns:"dungeon-progress" json:"dungeon-progress" xml:"dungeon-progress"`
	NpctalkmessageSelectJoinFaction          NpctalkmessageSelectJoinFaction `bns:"select-join-faction" json:"select-join-faction" xml:"select-join-faction"`
	NpctalkmessageGuildCustomize             NpctalkmessageGuildCustomize `bns:"guild-customize" json:"guild-customize" xml:"guild-customize"`
	NpctalkmessageJobChangeJoin              NpctalkmessageJobChangeJoin `bns:"job-change-join" json:"job-change-join" xml:"job-change-join"`
	NpctalkmessageJobChangeShow              NpctalkmessageJobChangeShow `bns:"job-change-show" json:"job-change-show" xml:"job-change-show"`
	NpctalkmessageRandomoptionReset          NpctalkmessageRandomoptionReset `bns:"randomoption-reset" json:"randomoption-reset" xml:"randomoption-reset"`
}

// 指定表名
func (Npctalkmessage) TableName() string {
	return "NpctalkmessageData.xml"
}

// 指定版本
func (Npctalkmessage) TableVersion() string {
	return "0.61"
}


// NpctalkmessageBranch 子结构
type NpctalkmessageBranch struct {
	InitialBranch  bool `bns:"initial-branch;max:0;default:n" json:"initial-branch" xml:"initial-branch,attr"`
	BranchMsg      []string `bns:"branch-msg;repeat:4;max:0" json:"branch-msg" xml:"branch-msg,attr"`
}

// NpctalkmessageQuestmessage 子结构
type NpctalkmessageQuestmessage struct {
	AcquireQuest          string `bns:"acquire-quest;max:0" json:"acquire-quest" xml:"acquire-quest,attr"`
	ProgressQuest         string `bns:"progress-quest;max:0" json:"progress-quest" xml:"progress-quest,attr"`
	ProgressMission       int8 `bns:"progress-mission;min:-128;max:127;default:0" json:"progress-mission" xml:"progress-mission,attr"`
	ProgressTalkcase      int8 `bns:"progress-talkcase;min:-128;max:127;default:0" json:"progress-talkcase" xml:"progress-talkcase,attr"`
	EndTalkSocialQuestOk  string `bns:"end-talk-social-quest-ok;max:0" json:"end-talk-social-quest-ok" xml:"end-talk-social-quest-ok,attr"`
	EndTalkSoundQuestOk   string `bns:"end-talk-sound-quest-ok;max:70" json:"end-talk-sound-quest-ok" xml:"end-talk-sound-quest-ok,attr"`
}

// NpctalkmessageTeleport 子结构
type NpctalkmessageTeleport struct {
}

// NpctalkmessageCraft 子结构
type NpctalkmessageCraft struct {
	CraftMessageType  NpctalkmessageCraftCraftMessageType `bns:"craft-message-type;max:0;default:none" json:"craft-message-type" xml:"craft-message-type,attr"`
}

// NpctalkmessageCraftCraftMessageType 枚举类型定义
type NpctalkmessageCraftCraftMessageType string

const (
	NpctalkmessageCraftCraftMessageType_NONE NpctalkmessageCraftCraftMessageType = "none"
	NpctalkmessageCraftCraftMessageType_JOIN NpctalkmessageCraftCraftMessageType = "join"
	NpctalkmessageCraftCraftMessageType_ASK NpctalkmessageCraftCraftMessageType = "ask"
	NpctalkmessageCraftCraftMessageType_BUSY NpctalkmessageCraftCraftMessageType = "busy"
	NpctalkmessageCraftCraftMessageType_RECEIVE NpctalkmessageCraftCraftMessageType = "receive"
	NpctalkmessageCraftCraftMessageType_NEED_LEVEL NpctalkmessageCraftCraftMessageType = "need-level"
	NpctalkmessageCraftCraftMessageType_FULL_CRAFT NpctalkmessageCraftCraftMessageType = "full-craft"
)

func (t *NpctalkmessageCraftCraftMessageType) UnmarshalText(text []byte) error {
	*t = NpctalkmessageCraftCraftMessageType(string(text))
	return nil
}


// NpctalkmessageFactionCoinExchange 子结构
type NpctalkmessageFactionCoinExchange struct {
}

// NpctalkmessageStore 子结构
type NpctalkmessageStore struct {
	StoreMessageType  NpctalkmessageStoreStoreMessageType `bns:"store-message-type;max:0;default:sale" json:"store-message-type" xml:"store-message-type,attr"`
}

// NpctalkmessageStoreStoreMessageType 枚举类型定义
type NpctalkmessageStoreStoreMessageType string

const (
	NpctalkmessageStoreStoreMessageType_SALE NpctalkmessageStoreStoreMessageType = "sale"
	NpctalkmessageStoreStoreMessageType_NOTAUTHORITY NpctalkmessageStoreStoreMessageType = "NotAuthority"
)

func (t *NpctalkmessageStoreStoreMessageType) UnmarshalText(text []byte) error {
	*t = NpctalkmessageStoreStoreMessageType(string(text))
	return nil
}


// NpctalkmessageWarehouse 子结构
type NpctalkmessageWarehouse struct {
}

// NpctalkmessageAuction 子结构
type NpctalkmessageAuction struct {
}

// NpctalkmessageDelivery 子结构
type NpctalkmessageDelivery struct {
}

// NpctalkmessageMakeSummoned 子结构
type NpctalkmessageMakeSummoned struct {
	EndTalkSocialOk  string `bns:"end-talk-social-ok;max:0" json:"end-talk-social-ok" xml:"end-talk-social-ok,attr"`
}

// NpctalkmessageSummonedBeautyShop 子结构
type NpctalkmessageSummonedBeautyShop struct {
}

// NpctalkmessageSummonedNameChange 子结构
type NpctalkmessageSummonedNameChange struct {
	EndTalkShowOk   string `bns:"end-talk-show-ok;max:70" json:"end-talk-show-ok" xml:"end-talk-show-ok,attr"`
	EndTalkSoundOk  string `bns:"end-talk-sound-ok;max:70" json:"end-talk-sound-ok" xml:"end-talk-sound-ok,attr"`
}

// NpctalkmessageCreateGuild 子结构
type NpctalkmessageCreateGuild struct {
	EndTalkSocialOk  string `bns:"end-talk-social-ok;max:0" json:"end-talk-social-ok" xml:"end-talk-social-ok,attr"`
	EndTalkSoundOk   string `bns:"end-talk-sound-ok;max:70" json:"end-talk-sound-ok" xml:"end-talk-sound-ok,attr"`
}

// NpctalkmessageJoinFaction 子结构
type NpctalkmessageJoinFaction struct {
	PopulationStatistics   NpctalkmessageJoinFactionPopulationStatistics `bns:"population-statistics;max:0;default:equal" json:"population-statistics" xml:"population-statistics,attr"`
	EndTalkSocialOk        string `bns:"end-talk-social-ok;max:0" json:"end-talk-social-ok" xml:"end-talk-social-ok,attr"`
	FailPopulationMessage  string `bns:"fail-population-message;max:0" json:"fail-population-message" xml:"fail-population-message,attr"`
}

// NpctalkmessageJoinFactionPopulationStatistics 枚举类型定义
type NpctalkmessageJoinFactionPopulationStatistics string

const (
	NpctalkmessageJoinFactionPopulationStatistics_NONE NpctalkmessageJoinFactionPopulationStatistics = "none"
	NpctalkmessageJoinFactionPopulationStatistics_FACTION_1_HIGH NpctalkmessageJoinFactionPopulationStatistics = "faction-1-high"
	NpctalkmessageJoinFactionPopulationStatistics_EQUAL NpctalkmessageJoinFactionPopulationStatistics = "equal"
	NpctalkmessageJoinFactionPopulationStatistics_FACTION_1_LOW NpctalkmessageJoinFactionPopulationStatistics = "faction-1-low"
	NpctalkmessageJoinFactionPopulationStatistics_JOINED_GUILD NpctalkmessageJoinFactionPopulationStatistics = "joined-guild"
	NpctalkmessageJoinFactionPopulationStatistics_TRANSFER_COOLTIME NpctalkmessageJoinFactionPopulationStatistics = "transfer-cooltime"
)

func (t *NpctalkmessageJoinFactionPopulationStatistics) UnmarshalText(text []byte) error {
	*t = NpctalkmessageJoinFactionPopulationStatistics(string(text))
	return nil
}


// NpctalkmessageTransferFaction 子结构
type NpctalkmessageTransferFaction struct {
	PopulationStatistics   NpctalkmessageTransferFactionPopulationStatistics `bns:"population-statistics;max:0;default:equal" json:"population-statistics" xml:"population-statistics,attr"`
	EndTalkSoundOk         string `bns:"end-talk-sound-ok;max:70" json:"end-talk-sound-ok" xml:"end-talk-sound-ok,attr"`
	FailPopulationMessage  string `bns:"fail-population-message;max:0" json:"fail-population-message" xml:"fail-population-message,attr"`
}

// NpctalkmessageTransferFactionPopulationStatistics 枚举类型定义
type NpctalkmessageTransferFactionPopulationStatistics string

const (
	NpctalkmessageTransferFactionPopulationStatistics_NONE NpctalkmessageTransferFactionPopulationStatistics = "none"
	NpctalkmessageTransferFactionPopulationStatistics_FACTION_1_HIGH NpctalkmessageTransferFactionPopulationStatistics = "faction-1-high"
	NpctalkmessageTransferFactionPopulationStatistics_EQUAL NpctalkmessageTransferFactionPopulationStatistics = "equal"
	NpctalkmessageTransferFactionPopulationStatistics_FACTION_1_LOW NpctalkmessageTransferFactionPopulationStatistics = "faction-1-low"
	NpctalkmessageTransferFactionPopulationStatistics_JOINED_GUILD NpctalkmessageTransferFactionPopulationStatistics = "joined-guild"
	NpctalkmessageTransferFactionPopulationStatistics_TRANSFER_COOLTIME NpctalkmessageTransferFactionPopulationStatistics = "transfer-cooltime"
)

func (t *NpctalkmessageTransferFactionPopulationStatistics) UnmarshalText(text []byte) error {
	*t = NpctalkmessageTransferFactionPopulationStatistics(string(text))
	return nil
}


// NpctalkmessageContributeGuildReputation 子结构
type NpctalkmessageContributeGuildReputation struct {
}

// NpctalkmessageDungeonProgress 子结构
type NpctalkmessageDungeonProgress struct {
	Dungeon  string `bns:"dungeon;max:0" json:"dungeon" xml:"dungeon,attr"`
}

// NpctalkmessageSelectJoinFaction 子结构
type NpctalkmessageSelectJoinFaction struct {
	PopulationStatistics  NpctalkmessageSelectJoinFactionPopulationStatistics `bns:"population-statistics;max:0;default:equal" json:"population-statistics" xml:"population-statistics,attr"`
	Msg                   []string `bns:"msg;repeat:2;max:0" json:"msg" xml:"msg,attr"`
	Faction               []string `bns:"faction;repeat:2;max:0" json:"faction" xml:"faction,attr"`
}

// NpctalkmessageSelectJoinFactionPopulationStatistics 枚举类型定义
type NpctalkmessageSelectJoinFactionPopulationStatistics string

const (
	NpctalkmessageSelectJoinFactionPopulationStatistics_NONE NpctalkmessageSelectJoinFactionPopulationStatistics = "none"
	NpctalkmessageSelectJoinFactionPopulationStatistics_FACTION_1_HIGH NpctalkmessageSelectJoinFactionPopulationStatistics = "faction-1-high"
	NpctalkmessageSelectJoinFactionPopulationStatistics_EQUAL NpctalkmessageSelectJoinFactionPopulationStatistics = "equal"
	NpctalkmessageSelectJoinFactionPopulationStatistics_FACTION_1_LOW NpctalkmessageSelectJoinFactionPopulationStatistics = "faction-1-low"
	NpctalkmessageSelectJoinFactionPopulationStatistics_JOINED_GUILD NpctalkmessageSelectJoinFactionPopulationStatistics = "joined-guild"
	NpctalkmessageSelectJoinFactionPopulationStatistics_TRANSFER_COOLTIME NpctalkmessageSelectJoinFactionPopulationStatistics = "transfer-cooltime"
)

func (t *NpctalkmessageSelectJoinFactionPopulationStatistics) UnmarshalText(text []byte) error {
	*t = NpctalkmessageSelectJoinFactionPopulationStatistics(string(text))
	return nil
}


// NpctalkmessageGuildCustomize 子结构
type NpctalkmessageGuildCustomize struct {
	GuildCustomizeMessageType  NpctalkmessageGuildCustomizeGuildCustomizeMessageType `bns:"guild-customize-message-type;max:0;default:EnterCustomize" json:"guild-customize-message-type" xml:"guild-customize-message-type,attr"`
}

// NpctalkmessageGuildCustomizeGuildCustomizeMessageType 枚举类型定义
type NpctalkmessageGuildCustomizeGuildCustomizeMessageType string

const (
	NpctalkmessageGuildCustomizeGuildCustomizeMessageType_NONE NpctalkmessageGuildCustomizeGuildCustomizeMessageType = "none"
	NpctalkmessageGuildCustomizeGuildCustomizeMessageType_ENTERCUSTOMIZE NpctalkmessageGuildCustomizeGuildCustomizeMessageType = "EnterCustomize"
	NpctalkmessageGuildCustomizeGuildCustomizeMessageType_NOTAUTHORITY NpctalkmessageGuildCustomizeGuildCustomizeMessageType = "NotAuthority"
	NpctalkmessageGuildCustomizeGuildCustomizeMessageType_ACTIVATEFACTION NpctalkmessageGuildCustomizeGuildCustomizeMessageType = "ActivateFaction"
	NpctalkmessageGuildCustomizeGuildCustomizeMessageType_WAITINGARENA NpctalkmessageGuildCustomizeGuildCustomizeMessageType = "WaitingArena"
)

func (t *NpctalkmessageGuildCustomizeGuildCustomizeMessageType) UnmarshalText(text []byte) error {
	*t = NpctalkmessageGuildCustomizeGuildCustomizeMessageType(string(text))
	return nil
}


// NpctalkmessageJobChangeJoin 子结构
type NpctalkmessageJobChangeJoin struct {
}

// NpctalkmessageJobChangeShow 子结构
type NpctalkmessageJobChangeShow struct {
}

// NpctalkmessageRandomoptionReset 子结构
type NpctalkmessageRandomoptionReset struct {
}
