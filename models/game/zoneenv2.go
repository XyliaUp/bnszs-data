package game

import (
	"bnszs-data/models"
)

// Zoneenv2 模型
type Zoneenv2 struct {
	models.Record
	Alias                                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	InitEnable                                bool `bns:"init-enable;max:0;default:y" json:"init-enable" xml:"init-enable,attr"`
	InitEnableDuration                        string `bns:"init-enable-duration;max:36000000;default:0" json:"init-enable-duration" xml:"init-enable-duration,attr"`
	Name2                                     string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	HideDisable                               bool `bns:"hide-disable;max:0;default:n" json:"hide-disable" xml:"hide-disable,attr"`
	Category                                  Zoneenv2Category `bns:"category;max:0;default:default" json:"category" xml:"category,attr"`
	RequiredFielditem                         string `bns:"required-fielditem;max:0" json:"required-fielditem" xml:"required-fielditem,attr"`
	ManipulateByItem                          string `bns:"manipulate-by-item;max:0" json:"manipulate-by-item" xml:"manipulate-by-item,attr"`
	ManipulateByItemCount                     int16 `bns:"manipulate-by-item-count;min:-32768;max:32767;default:1" json:"manipulate-by-item-count" xml:"manipulate-by-item-count,attr"`
	ShowRequireManipulateByItemMessage        bool `bns:"show-require-manipulate-by-item-message;max:0;default:n" json:"show-require-manipulate-by-item-message" xml:"show-require-manipulate-by-item-message,attr"`
	ConsumeItemByManipulate                   bool `bns:"consume-item-by-manipulate;max:0;default:y" json:"consume-item-by-manipulate" xml:"consume-item-by-manipulate,attr"`
	BroadcastManipulateCinematic              string `bns:"broadcast-manipulate-cinematic;max:0" json:"broadcast-manipulate-cinematic" xml:"broadcast-manipulate-cinematic,attr"`
	ShowConfirmType                           Zoneenv2ShowConfirmType `bns:"show-confirm-type;max:0;default:none" json:"show-confirm-type" xml:"show-confirm-type,attr"`
	ManipulateNotificationRange               Zoneenv2ManipulateNotificationRange `bns:"manipulate-notification-range;max:0;default:none" json:"manipulate-notification-range" xml:"manipulate-notification-range,attr"`
	RequiredFactionScore                      int32 `bns:"required-faction-score;default:0" json:"required-faction-score" xml:"required-faction-score,attr"`
	RequiredFactionScoreMax                   int32 `bns:"required-faction-score-max;default:0" json:"required-faction-score-max" xml:"required-faction-score-max,attr"`
	ConsumeFactionScore                       bool `bns:"consume-faction-score;max:0;default:y" json:"consume-faction-score" xml:"consume-faction-score,attr"`
	ManipulateDuration                        string `bns:"manipulate-duration;min:-2147483647;default:0" json:"manipulate-duration" xml:"manipulate-duration,attr"`
	ManipulatedEffect                         string `bns:"manipulated-effect;max:0" json:"manipulated-effect" xml:"manipulated-effect,attr"`
	MainFactionEffect                         string `bns:"main-faction-effect;max:0" json:"main-faction-effect" xml:"main-faction-effect,attr"`
	MainFactionEffectDistance                 models.Distance `bns:"main-faction-effect-distance;min:-32768;max:32767;default:0" json:"main-faction-effect-distance" xml:"main-faction-effect-distance,attr"`
	CannotManipulateEffect                    string `bns:"cannot-manipulate-effect;max:0" json:"cannot-manipulate-effect" xml:"cannot-manipulate-effect,attr"`
	CannotManipulateInCombat                  bool `bns:"cannot-manipulate-in-combat;max:0;default:n" json:"cannot-manipulate-in-combat" xml:"cannot-manipulate-in-combat,attr"`
	CannotManipulateInMaxInstantHeartCount    bool `bns:"cannot-manipulate-in-max-instant-heart-count;max:0;default:n" json:"cannot-manipulate-in-max-instant-heart-count" xml:"cannot-manipulate-in-max-instant-heart-count,attr"`
	RequiredJoinedMainFaction                 bool `bns:"required-joined-main-faction;max:0;default:n" json:"required-joined-main-faction" xml:"required-joined-main-faction,attr"`
	RequiredActivatedMainFaction              bool `bns:"required-activated-main-faction;max:0;default:n" json:"required-activated-main-faction" xml:"required-activated-main-faction,attr"`
	RequiredActivatedFaction                  string `bns:"required-activated-faction;max:0" json:"required-activated-faction" xml:"required-activated-faction,attr"`
	RespawnDuration                           string `bns:"respawn-duration;max:36000000;default:0" json:"respawn-duration" xml:"respawn-duration,attr"`
	Rollback                                  bool `bns:"rollback;max:0;default:n" json:"rollback" xml:"rollback,attr"`
	MaxHp                                     int16 `bns:"max-hp;max:10000;default:0" json:"max-hp" xml:"max-hp,attr"`
	AttackSkill                               []string `bns:"attack-skill;repeat:4;max:0" json:"attack-skill" xml:"attack-skill,attr"`
	AttackSkill3                              []string `bns:"attack-skill3;repeat:4;max:0" json:"attack-skill3" xml:"attack-skill3,attr"`
	DiceResultBroadcast                       bool `bns:"dice-result-broadcast;max:0;default:n" json:"dice-result-broadcast" xml:"dice-result-broadcast,attr"`
	SaveAuthorizer                            bool `bns:"save-authorizer;max:0;default:n" json:"save-authorizer" xml:"save-authorizer,attr"`
	OccurrenceEventInRespawn                  bool `bns:"occurrence-event-in-respawn;max:0;default:n" json:"occurrence-event-in-respawn" xml:"occurrence-event-in-respawn,attr"`
	Reward                                    string `bns:"reward;max:0" json:"reward" xml:"reward,attr"`
	JobRewardBladeMaster                      string `bns:"job-reward-blade-master;max:0" json:"job-reward-blade-master" xml:"job-reward-blade-master,attr"`
	JobRewardKungFuFighter                    string `bns:"job-reward-kung-fu-fighter;max:0" json:"job-reward-kung-fu-fighter" xml:"job-reward-kung-fu-fighter,attr"`
	JobRewardForceMaster                      string `bns:"job-reward-force-master;max:0" json:"job-reward-force-master" xml:"job-reward-force-master,attr"`
	JobRewardShooter                          string `bns:"job-reward-shooter;max:0" json:"job-reward-shooter" xml:"job-reward-shooter,attr"`
	JobRewardDestroyer                        string `bns:"job-reward-destroyer;max:0" json:"job-reward-destroyer" xml:"job-reward-destroyer,attr"`
	JobRewardSummoner                         string `bns:"job-reward-summoner;max:0" json:"job-reward-summoner" xml:"job-reward-summoner,attr"`
	JobRewardAssassin                         string `bns:"job-reward-assassin;max:0" json:"job-reward-assassin" xml:"job-reward-assassin,attr"`
	JobRewardSwordMaster                      string `bns:"job-reward-sword-master;max:0" json:"job-reward-sword-master" xml:"job-reward-sword-master,attr"`
	JobRewardWarlock                          string `bns:"job-reward-warlock;max:0" json:"job-reward-warlock" xml:"job-reward-warlock,attr"`
	JobRewardSoulFighter                      string `bns:"job-reward-soul-fighter;max:0" json:"job-reward-soul-fighter" xml:"job-reward-soul-fighter,attr"`
	JobRewardWarrior                          string `bns:"job-reward-warrior;max:0" json:"job-reward-warrior" xml:"job-reward-warrior,attr"`
	JobRewardArcher                           string `bns:"job-reward-archer;max:0" json:"job-reward-archer" xml:"job-reward-archer,attr"`
	JobRewardSpearMaster                      string `bns:"job-reward-spear-master;max:0" json:"job-reward-spear-master" xml:"job-reward-spear-master,attr"`
	JobRewardThunderer                        string `bns:"job-reward-thunderer;max:0" json:"job-reward-thunderer" xml:"job-reward-thunderer,attr"`
	JobRewardDualBlader                       string `bns:"job-reward-dual-blader;max:0" json:"job-reward-dual-blader" xml:"job-reward-dual-blader,attr"`
	JobRewardBard                             string `bns:"job-reward-bard;max:0" json:"job-reward-bard" xml:"job-reward-bard,attr"`
	BroadcastPickupRewardToWorld              bool `bns:"broadcast-pickup-reward-to-world;max:0;default:n" json:"broadcast-pickup-reward-to-world" xml:"broadcast-pickup-reward-to-world,attr"`
	AcquireRewardToInventory                  bool `bns:"acquire-reward-to-inventory;max:0;default:n" json:"acquire-reward-to-inventory" xml:"acquire-reward-to-inventory,attr"`
	RewardFactionScore                        int32 `bns:"reward-faction-score;default:0" json:"reward-faction-score" xml:"reward-faction-score,attr"`
	GainFactionScoreShowname                  string `bns:"gain-faction-score-showname;max:256" json:"gain-faction-score-showname" xml:"gain-faction-score-showname,attr"`
	CasterAnimname                            string `bns:"caster-animname;max:50" json:"caster-animname" xml:"caster-animname,attr"`
	CasterShowname                            string `bns:"caster-showname;max:256" json:"caster-showname" xml:"caster-showname,attr"`
	CasterPickingAnimname                     string `bns:"caster-picking-animname;max:50" json:"caster-picking-animname" xml:"caster-picking-animname,attr"`
	CasterManipulateFinishShowname            string `bns:"caster-manipulate-finish-showname;max:50" json:"caster-manipulate-finish-showname" xml:"caster-manipulate-finish-showname,attr"`
	EnvAnimname                               string `bns:"env-animname;max:50" json:"env-animname" xml:"env-animname,attr"`
	EnvSoundName                              string `bns:"env-sound-name;max:50" json:"env-sound-name" xml:"env-sound-name,attr"`
	ActionName2                               string `bns:"action-name2;max:0" json:"action-name2" xml:"action-name2,attr"`
	ActionDesc2                               string `bns:"action-desc2;max:0" json:"action-desc2" xml:"action-desc2,attr"`
	HideClose                                 bool `bns:"hide-close;max:0;default:n" json:"hide-close" xml:"hide-close,attr"`
	HideEmpty                                 bool `bns:"hide-empty;max:0;default:n" json:"hide-empty" xml:"hide-empty,attr"`
	TooltipOption                             bool `bns:"tooltip-option;max:0;default:n" json:"tooltip-option" xml:"tooltip-option,attr"`
	ShowQuestIndicator                        bool `bns:"show-quest-indicator;max:0;default:n" json:"show-quest-indicator" xml:"show-quest-indicator,attr"`
	DefaultIndicatorImage                     string `bns:"default-indicator-image;max:256" json:"default-indicator-image" xml:"default-indicator-image,attr"`
	ForwardingTypes                           Zoneenv2ForwardingTypes `bns:"forwarding-types;repeat:20;max:0" json:"forwarding-types" xml:"forwarding-types,attr"`
	Quests                                    []string `bns:"quests;repeat:20;max:0" json:"quests" xml:"quests,attr"`
	Missions                                  []int8 `bns:"missions;repeat:20;min:-128;max:127" json:"missions" xml:"missions,attr"`
	Cases                                     []int8 `bns:"cases;repeat:20;min:-128;max:127" json:"cases" xml:"cases,attr"`
	CaseSubtypes                              []int16 `bns:"case-subtypes;repeat:20;min:-32768;max:32767" json:"case-subtypes" xml:"case-subtypes,attr"`
	LootForwardingTypes                       Zoneenv2LootForwardingTypes `bns:"loot-forwarding-types;repeat:8;max:0" json:"loot-forwarding-types" xml:"loot-forwarding-types,attr"`
	LootQuests                                []string `bns:"loot-quests;repeat:8;max:0" json:"loot-quests" xml:"loot-quests,attr"`
	LootMissions                              []int8 `bns:"loot-missions;repeat:8;min:-128;max:127" json:"loot-missions" xml:"loot-missions,attr"`
	LootCases                                 []int8 `bns:"loot-cases;repeat:8;min:-128;max:127" json:"loot-cases" xml:"loot-cases,attr"`
	LootItem                                  []string `bns:"loot-item;repeat:8;max:0" json:"loot-item" xml:"loot-item,attr"`
	Lootable                                  bool `bns:"lootable;max:0" json:"lootable" xml:"lootable,attr"`
	Attraction                                string `bns:"attraction;max:0" json:"attraction" xml:"attraction,attr"`
	CasterReactionAttach                      string `bns:"caster-reaction-attach;max:256" json:"caster-reaction-attach" xml:"caster-reaction-attach,attr"`
	SpawnMesh                                 string `bns:"spawn-mesh;max:70" json:"spawn-mesh" xml:"spawn-mesh,attr"`
	SpawnAnimset                              string `bns:"spawn-animset;max:70" json:"spawn-animset" xml:"spawn-animset,attr"`
	ImageText                                 string `bns:"image-text;max:0" json:"image-text" xml:"image-text,attr"`
	MapunitImageEnableCloseTrueImageset       string `bns:"mapunit-image-enable-close-true-imageset;max:256" json:"mapunit-image-enable-close-true-imageset" xml:"mapunit-image-enable-close-true-imageset,attr"`
	MapunitImageEnableCloseTrueOverImageset   string `bns:"mapunit-image-enable-close-true-over-imageset;max:256" json:"mapunit-image-enable-close-true-over-imageset" xml:"mapunit-image-enable-close-true-over-imageset,attr"`
	MapunitImageEnableCloseTrueSizeX          int16 `bns:"mapunit-image-enable-close-true-size-x;min:-32768;max:32767;default:0" json:"mapunit-image-enable-close-true-size-x" xml:"mapunit-image-enable-close-true-size-x,attr"`
	MapunitImageEnableCloseTrueSizeY          int16 `bns:"mapunit-image-enable-close-true-size-y;min:-32768;max:32767;default:0" json:"mapunit-image-enable-close-true-size-y" xml:"mapunit-image-enable-close-true-size-y,attr"`
	MapunitImageEnableCloseFalseImageset      string `bns:"mapunit-image-enable-close-false-imageset;max:256" json:"mapunit-image-enable-close-false-imageset" xml:"mapunit-image-enable-close-false-imageset,attr"`
	MapunitImageEnableCloseFalseOverImageset  string `bns:"mapunit-image-enable-close-false-over-imageset;max:256" json:"mapunit-image-enable-close-false-over-imageset" xml:"mapunit-image-enable-close-false-over-imageset,attr"`
	MapunitImageEnableCloseFalseSizeX         int16 `bns:"mapunit-image-enable-close-false-size-x;min:-32768;max:32767;default:0" json:"mapunit-image-enable-close-false-size-x" xml:"mapunit-image-enable-close-false-size-x,attr"`
	MapunitImageEnableCloseFalseSizeY         int16 `bns:"mapunit-image-enable-close-false-size-y;min:-32768;max:32767;default:0" json:"mapunit-image-enable-close-false-size-y" xml:"mapunit-image-enable-close-false-size-y,attr"`
	MapunitImageEnableOpenImageset            string `bns:"mapunit-image-enable-open-imageset;max:256" json:"mapunit-image-enable-open-imageset" xml:"mapunit-image-enable-open-imageset,attr"`
	MapunitImageEnableOpenOverImageset        string `bns:"mapunit-image-enable-open-over-imageset;max:256" json:"mapunit-image-enable-open-over-imageset" xml:"mapunit-image-enable-open-over-imageset,attr"`
	MapunitImageEnableOpenSizeX               int16 `bns:"mapunit-image-enable-open-size-x;min:-32768;max:32767;default:0" json:"mapunit-image-enable-open-size-x" xml:"mapunit-image-enable-open-size-x,attr"`
	MapunitImageEnableOpenSizeY               int16 `bns:"mapunit-image-enable-open-size-y;min:-32768;max:32767;default:0" json:"mapunit-image-enable-open-size-y" xml:"mapunit-image-enable-open-size-y,attr"`
	MapunitImageDisableImageset               string `bns:"mapunit-image-disable-imageset;max:256" json:"mapunit-image-disable-imageset" xml:"mapunit-image-disable-imageset,attr"`
	MapunitImageDisableOverImageset           string `bns:"mapunit-image-disable-over-imageset;max:256" json:"mapunit-image-disable-over-imageset" xml:"mapunit-image-disable-over-imageset,attr"`
	MapunitImageDisableSizeX                  int16 `bns:"mapunit-image-disable-size-x;min:-32768;max:32767;default:0" json:"mapunit-image-disable-size-x" xml:"mapunit-image-disable-size-x,attr"`
	MapunitImageDisableSizeY                  int16 `bns:"mapunit-image-disable-size-y;min:-32768;max:32767;default:0" json:"mapunit-image-disable-size-y" xml:"mapunit-image-disable-size-y,attr"`
	MapunitImageUnconfirmedImageset           string `bns:"mapunit-image-unconfirmed-imageset;max:256" json:"mapunit-image-unconfirmed-imageset" xml:"mapunit-image-unconfirmed-imageset,attr"`
	MapunitImageUnconfirmedOverImageset       string `bns:"mapunit-image-unconfirmed-over-imageset;max:256" json:"mapunit-image-unconfirmed-over-imageset" xml:"mapunit-image-unconfirmed-over-imageset,attr"`
	MapunitImageUnconfirmedSizeX              int16 `bns:"mapunit-image-unconfirmed-size-x;min:-32768;max:32767;default:0" json:"mapunit-image-unconfirmed-size-x" xml:"mapunit-image-unconfirmed-size-x,attr"`
	MapunitImageUnconfirmedSizeY              int16 `bns:"mapunit-image-unconfirmed-size-y;min:-32768;max:32767;default:0" json:"mapunit-image-unconfirmed-size-y" xml:"mapunit-image-unconfirmed-size-y,attr"`
	ForceShowNameplate                        bool `bns:"force-show-nameplate;max:0;default:n" json:"force-show-nameplate" xml:"force-show-nameplate,attr"`
	NeedToShowProbability                     bool `bns:"need-to-show-probability;max:0;default:n" json:"need-to-show-probability" xml:"need-to-show-probability,attr"`
	Zoneenv2Button                            Zoneenv2Button `bns:"button" json:"button" xml:"button"`
	Zoneenv2Chest                             Zoneenv2Chest `bns:"chest" json:"chest" xml:"chest"`
	Zoneenv2Pot                               Zoneenv2Pot `bns:"pot" json:"pot" xml:"pot"`
	Zoneenv2Gate                              Zoneenv2Gate `bns:"gate" json:"gate" xml:"gate"`
	Zoneenv2Wall                              Zoneenv2Wall `bns:"wall" json:"wall" xml:"wall"`
	Zoneenv2Refiner                           Zoneenv2Refiner `bns:"refiner" json:"refiner" xml:"refiner"`
	Zoneenv2ControlPoint                      Zoneenv2ControlPoint `bns:"control-point" json:"control-point" xml:"control-point"`
	Zoneenv2Portal                            Zoneenv2Portal `bns:"portal" json:"portal" xml:"portal"`
	Zoneenv2PortalList                        Zoneenv2PortalList `bns:"portal-list" json:"portal-list" xml:"portal-list"`
	Zoneenv2FootSwitch                        Zoneenv2FootSwitch `bns:"foot-switch" json:"foot-switch" xml:"foot-switch"`
	Zoneenv2EffectRegion                      Zoneenv2EffectRegion `bns:"effect-region" json:"effect-region" xml:"effect-region"`
	Zoneenv2Airdash                           Zoneenv2Airdash `bns:"airdash" json:"airdash" xml:"airdash"`
	Zoneenv2AirdashLeave                      Zoneenv2AirdashLeave `bns:"airdash-leave" json:"airdash-leave" xml:"airdash-leave"`
	Zoneenv2OceanicRegion                     Zoneenv2OceanicRegion `bns:"oceanic-region" json:"oceanic-region" xml:"oceanic-region"`
	Zoneenv2FallDeath                         Zoneenv2FallDeath `bns:"fall-death" json:"fall-death" xml:"fall-death"`
	Zoneenv2MultipleLoop                      Zoneenv2MultipleLoop `bns:"multiple-loop" json:"multiple-loop" xml:"multiple-loop"`
	Zoneenv2Deck                              Zoneenv2Deck `bns:"deck" json:"deck" xml:"deck"`
	Zoneenv2FishingPoint                      Zoneenv2FishingPoint `bns:"fishing-point" json:"fishing-point" xml:"fishing-point"`
	Zoneenv2AttractionPopup                   Zoneenv2AttractionPopup `bns:"attraction-popup" json:"attraction-popup" xml:"attraction-popup"`
	Zoneenv2EnterArenaDungeonlobby            Zoneenv2EnterArenaDungeonlobby `bns:"enter-arena-dungeonlobby" json:"enter-arena-dungeonlobby" xml:"enter-arena-dungeonlobby"`
	Zoneenv2Board                             Zoneenv2Board `bns:"board" json:"board" xml:"board"`
}

// 指定表名
func (Zoneenv2) TableName() string {
	return "Zoneenv2Data.xml"
}

// 指定版本
func (Zoneenv2) TableVersion() string {
	return "5.0"
}


// Zoneenv2Category 枚举类型定义
type Zoneenv2Category string

const (
	Zoneenv2Category_COLLECT Zoneenv2Category = "collect"
	Zoneenv2Category_MANIPULATE Zoneenv2Category = "manipulate"
	Zoneenv2Category_PICK_UP Zoneenv2Category = "pick-up"
	Zoneenv2Category_PUT_DOWN Zoneenv2Category = "put-down"
	Zoneenv2Category_RECHARGE_HEART Zoneenv2Category = "recharge-heart"
	Zoneenv2Category_DEFAULT Zoneenv2Category = "default"
)

func (t *Zoneenv2Category) UnmarshalText(text []byte) error {
	*t = Zoneenv2Category(string(text))
	return nil
}


// Zoneenv2ShowConfirmType 枚举类型定义
type Zoneenv2ShowConfirmType string

const (
	Zoneenv2ShowConfirmType_NONE Zoneenv2ShowConfirmType = "none"
	Zoneenv2ShowConfirmType_MANIPULATE_CONSUME_ITEM Zoneenv2ShowConfirmType = "manipulate-consume-item"
)

func (t *Zoneenv2ShowConfirmType) UnmarshalText(text []byte) error {
	*t = Zoneenv2ShowConfirmType(string(text))
	return nil
}


// Zoneenv2ManipulateNotificationRange 枚举类型定义
type Zoneenv2ManipulateNotificationRange string

const (
	Zoneenv2ManipulateNotificationRange_NONE Zoneenv2ManipulateNotificationRange = "none"
	Zoneenv2ManipulateNotificationRange_PARTY Zoneenv2ManipulateNotificationRange = "party"
	Zoneenv2ManipulateNotificationRange_TEAM Zoneenv2ManipulateNotificationRange = "team"
)

func (t *Zoneenv2ManipulateNotificationRange) UnmarshalText(text []byte) error {
	*t = Zoneenv2ManipulateNotificationRange(string(text))
	return nil
}


// Zoneenv2ForwardingTypes 枚举类型定义
type Zoneenv2ForwardingTypes string

const (
	Zoneenv2ForwardingTypes_PROGRESS_MISSION Zoneenv2ForwardingTypes = "progress-mission"
	Zoneenv2ForwardingTypes_ACQUIRE_QUEST Zoneenv2ForwardingTypes = "acquire-quest"
	Zoneenv2ForwardingTypes_SKILL_TARGET Zoneenv2ForwardingTypes = "skill-target"
	Zoneenv2ForwardingTypes_MISSION_STEP_ROLLBACK Zoneenv2ForwardingTypes = "mission-step-rollback"
)

func (t *Zoneenv2ForwardingTypes) UnmarshalText(text []byte) error {
	*t = Zoneenv2ForwardingTypes(string(text))
	return nil
}


// Zoneenv2LootForwardingTypes 枚举类型定义
type Zoneenv2LootForwardingTypes string

const (
	Zoneenv2LootForwardingTypes_PROGRESS_MISSION Zoneenv2LootForwardingTypes = "progress-mission"
	Zoneenv2LootForwardingTypes_ACQUIRE_QUEST Zoneenv2LootForwardingTypes = "acquire-quest"
	Zoneenv2LootForwardingTypes_SKILL_TARGET Zoneenv2LootForwardingTypes = "skill-target"
	Zoneenv2LootForwardingTypes_MISSION_STEP_ROLLBACK Zoneenv2LootForwardingTypes = "mission-step-rollback"
)

func (t *Zoneenv2LootForwardingTypes) UnmarshalText(text []byte) error {
	*t = Zoneenv2LootForwardingTypes(string(text))
	return nil
}


// Zoneenv2Button 子结构
type Zoneenv2Button struct {
	EnableCreateSoloParty  bool `bns:"enable-create-solo-party;max:0;default:n" json:"enable-create-solo-party" xml:"enable-create-solo-party,attr"`
}

// Zoneenv2Chest 子结构
type Zoneenv2Chest struct {
	ExpeditionType  Zoneenv2ChestExpeditionType `bns:"expedition-type;max:0;default:none" json:"expedition-type" xml:"expedition-type,attr"`
	Expedition      string `bns:"expedition;max:0" json:"expedition" xml:"expedition,attr"`
}

// Zoneenv2ChestExpeditionType 枚举类型定义
type Zoneenv2ChestExpeditionType string

const (
	Zoneenv2ChestExpeditionType_NONE Zoneenv2ChestExpeditionType = "none"
	Zoneenv2ChestExpeditionType_COLLECTION Zoneenv2ChestExpeditionType = "collection"
	Zoneenv2ChestExpeditionType_CARD Zoneenv2ChestExpeditionType = "card"
	Zoneenv2ChestExpeditionType_MONSTER Zoneenv2ChestExpeditionType = "monster"
	Zoneenv2ChestExpeditionType_STORY Zoneenv2ChestExpeditionType = "story"
	Zoneenv2ChestExpeditionType_VIEW_POINT Zoneenv2ChestExpeditionType = "view-point"
)

func (t *Zoneenv2ChestExpeditionType) UnmarshalText(text []byte) error {
	*t = Zoneenv2ChestExpeditionType(string(text))
	return nil
}


// Zoneenv2Pot 子结构
type Zoneenv2Pot struct {
}

// Zoneenv2Gate 子结构
type Zoneenv2Gate struct {
}

// Zoneenv2Wall 子结构
type Zoneenv2Wall struct {
}

// Zoneenv2Refiner 子结构
type Zoneenv2Refiner struct {
	OccupationDuration          string `bns:"occupation-duration;min:-2147483647;default:0" json:"occupation-duration" xml:"occupation-duration,attr"`
	TryRefiningDuration         string `bns:"try-refining-duration;min:-2147483647;default:0" json:"try-refining-duration" xml:"try-refining-duration,attr"`
	BaseRefiningDuration        string `bns:"base-refining-duration;min:-2147483647;default:0" json:"base-refining-duration" xml:"base-refining-duration,attr"`
	AccroachDuration            string `bns:"accroach-duration;min:-2147483647;default:0" json:"accroach-duration" xml:"accroach-duration,attr"`
	GiveFactionScoreDuration    string `bns:"give-faction-score-duration;min:-2147483647;default:0" json:"give-faction-score-duration" xml:"give-faction-score-duration,attr"`
	RespawnDurationInRefined    string `bns:"respawn-duration-in-refined;min:-2147483647;default:0" json:"respawn-duration-in-refined" xml:"respawn-duration-in-refined,attr"`
	RefineFactionScore          int32 `bns:"refine-faction-score;min:-2147483647;default:0" json:"refine-faction-score" xml:"refine-faction-score,attr"`
	RefinedRewardItem           string `bns:"refined-reward-item;max:0" json:"refined-reward-item" xml:"refined-reward-item,attr"`
	RefinedRewardItemBaseCount  int16 `bns:"refined-reward-item-base-count;min:-32768;max:32767;default:0" json:"refined-reward-item-base-count" xml:"refined-reward-item-base-count,attr"`
	RefinedEffect               string `bns:"refined-effect;max:0" json:"refined-effect" xml:"refined-effect,attr"`
	RefinedEffectDistance       models.Distance `bns:"refined-effect-distance;min:-32768;max:32767;default:0" json:"refined-effect-distance" xml:"refined-effect-distance,attr"`
	RefiningDisable             bool `bns:"refining-disable;max:0;default:n" json:"refining-disable" xml:"refining-disable,attr"`
	OccputationEffect           string `bns:"occputation-effect;max:0" json:"occputation-effect" xml:"occputation-effect,attr"`
	OccputationEffectDistance   models.Distance `bns:"occputation-effect-distance;min:-32768;max:32767;default:0" json:"occputation-effect-distance" xml:"occputation-effect-distance,attr"`
	OccupyActionIcon            models.Icon `bns:"occupy-action-icon;max:32767" json:"occupy-action-icon" xml:"occupy-action-icon,attr"`
	OccupyActionName            string `bns:"occupy-action-name;max:0" json:"occupy-action-name" xml:"occupy-action-name,attr"`
	OccupyCasterShowname        string `bns:"occupy-caster-showname;max:256" json:"occupy-caster-showname" xml:"occupy-caster-showname,attr"`
	TryRefineActionIcon         models.Icon `bns:"try-refine-action-icon;max:32767" json:"try-refine-action-icon" xml:"try-refine-action-icon,attr"`
	TryRefineActionName         string `bns:"try-refine-action-name;max:0" json:"try-refine-action-name" xml:"try-refine-action-name,attr"`
	TryRefineCasterShowname     string `bns:"try-refine-caster-showname;max:256" json:"try-refine-caster-showname" xml:"try-refine-caster-showname,attr"`
	GiveScoreActionIcon         models.Icon `bns:"give-score-action-icon;max:32767" json:"give-score-action-icon" xml:"give-score-action-icon,attr"`
	GiveScoreActionName         string `bns:"give-score-action-name;max:0" json:"give-score-action-name" xml:"give-score-action-name,attr"`
	GiveScoreSocial             string `bns:"give-score-social;max:0" json:"give-score-social" xml:"give-score-social,attr"`
	GiveScoreCasterShowname     string `bns:"give-score-caster-showname;max:256" json:"give-score-caster-showname" xml:"give-score-caster-showname,attr"`
	AccroachActionIcon          models.Icon `bns:"accroach-action-icon;max:32767" json:"accroach-action-icon" xml:"accroach-action-icon,attr"`
	AccroachActionName          string `bns:"accroach-action-name;max:0" json:"accroach-action-name" xml:"accroach-action-name,attr"`
	AccroachCasterShowname      string `bns:"accroach-caster-showname;max:256" json:"accroach-caster-showname" xml:"accroach-caster-showname,attr"`
	AccroachStartKismet         string `bns:"accroach-start-kismet;max:50" json:"accroach-start-kismet" xml:"accroach-start-kismet,attr"`
	AccroachEndKismet           string `bns:"accroach-end-kismet;max:50" json:"accroach-end-kismet" xml:"accroach-end-kismet,attr"`
	FriendGateStartKismet       string `bns:"friend-gate-start-kismet;max:50" json:"friend-gate-start-kismet" xml:"friend-gate-start-kismet,attr"`
	FriendGateEndKismet         string `bns:"friend-gate-end-kismet;max:50" json:"friend-gate-end-kismet" xml:"friend-gate-end-kismet,attr"`
	EnemyGateStartKismet        string `bns:"enemy-gate-start-kismet;max:50" json:"enemy-gate-start-kismet" xml:"enemy-gate-start-kismet,attr"`
	EnemyGateEndKismet          string `bns:"enemy-gate-end-kismet;max:50" json:"enemy-gate-end-kismet" xml:"enemy-gate-end-kismet,attr"`
	RefinerUiIndex              int8 `bns:"refiner-ui-index;min:1;max:3;default:1" json:"refiner-ui-index" xml:"refiner-ui-index,attr"`
}

// Zoneenv2ControlPoint 子结构
type Zoneenv2ControlPoint struct {
	ManipulationRequiredFieldItem   string `bns:"manipulation-required-field-item;max:0" json:"manipulation-required-field-item" xml:"manipulation-required-field-item,attr"`
	ManipulationDropFieldItem       string `bns:"manipulation-drop-field-item;max:0" json:"manipulation-drop-field-item" xml:"manipulation-drop-field-item,attr"`
	OccupationZoneScore             int16 `bns:"occupation-zone-score;max:32767;default:0" json:"occupation-zone-score" xml:"occupation-zone-score,attr"`
	OccupationBonusZoneScorePerSec  int16 `bns:"occupation-bonus-zone-score-per-sec;max:32767;default:0" json:"occupation-bonus-zone-score-per-sec" xml:"occupation-bonus-zone-score-per-sec,attr"`
	FriendOccupationAdditiveEffect  string `bns:"friend-occupation-additive-effect;max:256" json:"friend-occupation-additive-effect" xml:"friend-occupation-additive-effect,attr"`
	EnemyOccupationAdditiveEffect   string `bns:"enemy-occupation-additive-effect;max:256" json:"enemy-occupation-additive-effect" xml:"enemy-occupation-additive-effect,attr"`
	FriendOccupationAdditiveSound   string `bns:"friend-occupation-additive-sound;max:256" json:"friend-occupation-additive-sound" xml:"friend-occupation-additive-sound,attr"`
	EnemyOccupationAdditiveSound    string `bns:"enemy-occupation-additive-sound;max:256" json:"enemy-occupation-additive-sound" xml:"enemy-occupation-additive-sound,attr"`
}

// Zoneenv2Portal 子结构
type Zoneenv2Portal struct {
	PortalType                Zoneenv2PortalPortalType `bns:"portal-type;max:0;default:door" json:"portal-type" xml:"portal-type,attr"`
	TransitZone               string `bns:"transit-zone;max:0" json:"transit-zone" xml:"transit-zone,attr"`
	TransitDungeon            string `bns:"transit-dungeon;max:0" json:"transit-dungeon" xml:"transit-dungeon,attr"`
	TransitReentrancePcspawn  bool `bns:"transit-reentrance-pcspawn;max:0;default:n" json:"transit-reentrance-pcspawn" xml:"transit-reentrance-pcspawn,attr"`
	TransitPcSpawn            int16 `bns:"transit-pc-spawn;min:-32768;max:32767;default:0" json:"transit-pc-spawn" xml:"transit-pc-spawn,attr"`
	TransitPcSpawnInArena     string `bns:"transit-pc-spawn-in-arena;max:0" json:"transit-pc-spawn-in-arena" xml:"transit-pc-spawn-in-arena,attr"`
	TransitLeaveCinematic     string `bns:"transit-leave-cinematic;max:0" json:"transit-leave-cinematic" xml:"transit-leave-cinematic,attr"`
	TransitEnterCinematic     string `bns:"transit-enter-cinematic;max:0" json:"transit-enter-cinematic" xml:"transit-enter-cinematic,attr"`
	Effect                    []string `bns:"effect;repeat:8;max:0" json:"effect" xml:"effect,attr"`
	TransitLeaveSocial        string `bns:"transit-leave-social;max:0" json:"transit-leave-social" xml:"transit-leave-social,attr"`
	TransitEnterSocial        string `bns:"transit-enter-social;max:0" json:"transit-enter-social" xml:"transit-enter-social,attr"`
	RequiredLevel             int8 `bns:"required-level;max:127;default:0" json:"required-level" xml:"required-level,attr"`
}

// Zoneenv2PortalPortalType 枚举类型定义
type Zoneenv2PortalPortalType string

const (
	Zoneenv2PortalPortalType_DOOR Zoneenv2PortalPortalType = "door"
	Zoneenv2PortalPortalType_BUTTON Zoneenv2PortalPortalType = "button"
)

func (t *Zoneenv2PortalPortalType) UnmarshalText(text []byte) error {
	*t = Zoneenv2PortalPortalType(string(text))
	return nil
}


// Zoneenv2PortalList 子结构
type Zoneenv2PortalList struct {
	PortalId  []string `bns:"portal-id;repeat:16;max:0" json:"portal-id" xml:"portal-id,attr"`
}

// Zoneenv2FootSwitch 子结构
type Zoneenv2FootSwitch struct {
}

// Zoneenv2EffectRegion 子结构
type Zoneenv2EffectRegion struct {
	Effect  []string `bns:"effect;repeat:4;max:0" json:"effect" xml:"effect,attr"`
}

// Zoneenv2Airdash 子结构
type Zoneenv2Airdash struct {
	AirdashLevel  int8 `bns:"airdash-level;min:-128;max:127;default:1" json:"airdash-level" xml:"airdash-level,attr"`
	Kismet        string `bns:"kismet;max:256" json:"kismet" xml:"kismet,attr"`
	Social        string `bns:"social;max:0" json:"social" xml:"social,attr"`
}

// Zoneenv2AirdashLeave 子结构
type Zoneenv2AirdashLeave struct {
	AirdashLevel        int8 `bns:"airdash-level;min:-128;max:127;default:1" json:"airdash-level" xml:"airdash-level,attr"`
	TransitZone         string `bns:"transit-zone;required:true;max:0" json:"transit-zone" xml:"transit-zone,attr"`
	TransitPcSpawn      int16 `bns:"transit-pc-spawn;min:-32768;max:32767;default:0" json:"transit-pc-spawn" xml:"transit-pc-spawn,attr"`
	TransitLeaveSocial  string `bns:"transit-leave-social;max:0" json:"transit-leave-social" xml:"transit-leave-social,attr"`
	TransitEnterSocial  string `bns:"transit-enter-social;max:0" json:"transit-enter-social" xml:"transit-enter-social,attr"`
}

// Zoneenv2OceanicRegion 子结构
type Zoneenv2OceanicRegion struct {
}

// Zoneenv2FallDeath 子结构
type Zoneenv2FallDeath struct {
}

// Zoneenv2MultipleLoop 子结构
type Zoneenv2MultipleLoop struct {
	LoopRestrictedEffect  string `bns:"loop-restricted-effect;required:true;max:0" json:"loop-restricted-effect" xml:"loop-restricted-effect,attr"`
}

// Zoneenv2Deck 子结构
type Zoneenv2Deck struct {
}

// Zoneenv2FishingPoint 子结构
type Zoneenv2FishingPoint struct {
	FishingField  string `bns:"fishing-field;max:0" json:"fishing-field" xml:"fishing-field,attr"`
}

// Zoneenv2AttractionPopup 子结构
type Zoneenv2AttractionPopup struct {
	EnvEntrance  string `bns:"env-entrance;required:true;max:0" json:"env-entrance" xml:"env-entrance,attr"`
}

// Zoneenv2EnterArenaDungeonlobby 子结构
type Zoneenv2EnterArenaDungeonlobby struct {
	EnterSealeddungeon  bool `bns:"enter-sealeddungeon;max:0;default:n" json:"enter-sealeddungeon" xml:"enter-sealeddungeon,attr"`
}

// Zoneenv2Board 子结构
type Zoneenv2Board struct {
}
