package game

import (
	"bnszs-data/models"
)

// Achievement 模型
type Achievement struct {
	models.Record
	Alias                                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Id                                   int16 `bns:"id;key:true;required:true;min:1;max:11000" json:"id" xml:"id,attr"`
	Step                                 int16 `bns:"step;key:true;required:true;min:1;max:8" json:"step" xml:"step,attr"`
	Job                                  models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	Deprecated                           bool `bns:"deprecated;max:0;default:n" json:"deprecated" xml:"deprecated,attr"`
	GoldServerDeprecated                 bool `bns:"gold-server-deprecated;max:0;default:n" json:"gold-server-deprecated" xml:"gold-server-deprecated,attr"`
	CompleteFromClient                   bool `bns:"complete-from-client;max:0;default:n" json:"complete-from-client" xml:"complete-from-client,attr"`
	RegisterRef                          []string `bns:"register-ref;repeat:5;max:0" json:"register-ref" xml:"register-ref,attr"`
	RegisterType                         AchievementRegisterType `bns:"register-type;repeat:5;max:0;default:none" json:"register-type" xml:"register-type,attr"`
	RegisterValue                        []int32 `bns:"register-value;repeat:5;min:-2147483647;default:0" json:"register-value" xml:"register-value,attr"`
	ProgressShow                         bool `bns:"progress-show;max:0;default:n" json:"progress-show" xml:"progress-show,attr"`
	StepCompleteRewardItem               []string `bns:"step-complete-reward-item;repeat:5;max:0" json:"step-complete-reward-item" xml:"step-complete-reward-item,attr"`
	StepCompleteRewardItemCount          []int16 `bns:"step-complete-reward-item-count;repeat:5;min:-32768;max:32767;default:0" json:"step-complete-reward-item-count" xml:"step-complete-reward-item-count,attr"`
	StepCompleteRewardGameCash           int64 `bns:"step-complete-reward-game-cash;min:-9223372036854775807;max:9223372036854775807;default:0" json:"step-complete-reward-game-cash" xml:"step-complete-reward-game-cash,attr"`
	StepCompleteRewardGameCashType       AchievementStepCompleteRewardGameCashType `bns:"step-complete-reward-game-cash-type;max:0;default:game-cash" json:"step-complete-reward-game-cash-type" xml:"step-complete-reward-game-cash-type,attr"`
	StepCompleteRewardSkillBuildUpPoint  int16 `bns:"step-complete-reward-skill-build-up-point;min:-32768;max:32767;default:0" json:"step-complete-reward-skill-build-up-point" xml:"step-complete-reward-skill-build-up-point,attr"`
	StepCompleteRewardType               AchievementStepCompleteRewardType `bns:"step-complete-reward-type;max:0" json:"step-complete-reward-type" xml:"step-complete-reward-type,attr"`
	StepCompleteRewardFinalItem          []string `bns:"step-complete-reward-final-item;repeat:5;max:0" json:"step-complete-reward-final-item" xml:"step-complete-reward-final-item,attr"`
	StepCompleteRewardFinalItemCount     []int16 `bns:"step-complete-reward-final-item-count;repeat:5;min:-32768;max:32767;default:0" json:"step-complete-reward-final-item-count" xml:"step-complete-reward-final-item-count,attr"`
	CurrentStepScore                     int16 `bns:"current-step-score;min:-32768;max:32767;default:0" json:"current-step-score" xml:"current-step-score,attr"`
	Ability                              AchievementAbility `bns:"ability;max:0;default:none" json:"ability" xml:"ability,attr"`
	AbilityValue                         int16 `bns:"ability-value;max:30000;default:0" json:"ability-value" xml:"ability-value,attr"`
	CompletedEffect                      string `bns:"completed-effect;max:0" json:"completed-effect" xml:"completed-effect,attr"`
	CompletedEffectCategory              AchievementCompletedEffectCategory `bns:"completed-effect-category;max:0;default:0" json:"completed-effect-category" xml:"completed-effect-category,attr"`
	CompletedEffectOrder                 int16 `bns:"completed-effect-order;max:32767;default:0" json:"completed-effect-order" xml:"completed-effect-order,attr"`
	TitleFontset                         string `bns:"title-fontset;max:256" json:"title-fontset" xml:"title-fontset,attr"`
	TitleBackgroundImage                 string `bns:"title-background-image;max:256" json:"title-background-image" xml:"title-background-image,attr"`
	TitleBackgroundImagePosX             float32 `bns:"title-background-image-pos-x;max:0;default:0" json:"title-background-image-pos-x" xml:"title-background-image-pos-x,attr"`
	TitleBackgroundImagePosY             float32 `bns:"title-background-image-pos-y;max:0;default:0" json:"title-background-image-pos-y" xml:"title-background-image-pos-y,attr"`
	Category1                            AchievementCategory1 `bns:"category-1;max:0;default:none" json:"category-1" xml:"category-1,attr"`
	Category2                            AchievementCategory2 `bns:"category-2;max:0;default:none" json:"category-2" xml:"category-2,attr"`
	MapGroup1                            string `bns:"map-group-1;max:0" json:"map-group-1" xml:"map-group-1,attr"`
	Icon                                 models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	Name2                                string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Description2                         string `bns:"description2;max:0" json:"description2" xml:"description2,attr"`
	TitleName                            string `bns:"title-name;max:0" json:"title-name" xml:"title-name,attr"`
	TitleImageText                       string `bns:"title-image-text;max:0" json:"title-image-text" xml:"title-image-text,attr"`
	TitleThumbnailIconText               string `bns:"title-thumbnail-icon-text;max:0" json:"title-thumbnail-icon-text" xml:"title-thumbnail-icon-text,attr"`
	SortNo                               int16 `bns:"sort-no;min:-32768;max:32767;default:0" json:"sort-no" xml:"sort-no,attr"`
	CompletedGameMessage                 string `bns:"completed-game-message;max:0" json:"completed-game-message" xml:"completed-game-message,attr"`
	TalkSocial                           string `bns:"talk-social;max:0" json:"talk-social" xml:"talk-social,attr"`
	TitleChatUiIcon                      models.Icon `bns:"title-chat-ui-icon;max:32767" json:"title-chat-ui-icon" xml:"title-chat-ui-icon,attr"`
	TitleThumbnailFrameFx                string `bns:"title-thumbnail-frame-fx;max:256" json:"title-thumbnail-frame-fx" xml:"title-thumbnail-frame-fx,attr"`
	TitleGrade                           int8 `bns:"title-grade;max:127;default:0" json:"title-grade" xml:"title-grade,attr"`
	TitleInfieldUiBorderEffect           int8 `bns:"title-infield-ui-border-effect;max:5;default:0" json:"title-infield-ui-border-effect" xml:"title-infield-ui-border-effect,attr"`
}

// 指定表名
func (Achievement) TableName() string {
	return "AchievementData.xml"
}

// 指定版本
func (Achievement) TableVersion() string {
	return "3.3"
}


// AchievementRegisterType 枚举类型定义
type AchievementRegisterType string

const (
	AchievementRegisterType_NONE AchievementRegisterType = "none"
	AchievementRegisterType_ABOVE AchievementRegisterType = "above"
	AchievementRegisterType_BELOW AchievementRegisterType = "below"
	AchievementRegisterType_BITS_ON AchievementRegisterType = "bits-on"
)

func (t *AchievementRegisterType) UnmarshalText(text []byte) error {
	*t = AchievementRegisterType(string(text))
	return nil
}


// AchievementStepCompleteRewardGameCashType 枚举类型定义
type AchievementStepCompleteRewardGameCashType string

const (
	AchievementStepCompleteRewardGameCashType_GAME_CASH AchievementStepCompleteRewardGameCashType = "game-cash"
	AchievementStepCompleteRewardGameCashType_BLUE AchievementStepCompleteRewardGameCashType = "blue"
	AchievementStepCompleteRewardGameCashType_RED AchievementStepCompleteRewardGameCashType = "red"
)

func (t *AchievementStepCompleteRewardGameCashType) UnmarshalText(text []byte) error {
	*t = AchievementStepCompleteRewardGameCashType(string(text))
	return nil
}


// AchievementStepCompleteRewardType 枚举类型定义
type AchievementStepCompleteRewardType string

const (
	AchievementStepCompleteRewardType_INVALID AchievementStepCompleteRewardType = "invalid"
	AchievementStepCompleteRewardType_ITEM AchievementStepCompleteRewardType = "item"
	AchievementStepCompleteRewardType_GAME_CASH AchievementStepCompleteRewardType = "game-cash"
	AchievementStepCompleteRewardType_SKILL_BUILD_UP_POINT AchievementStepCompleteRewardType = "skill-build-up-point"
)

func (t *AchievementStepCompleteRewardType) UnmarshalText(text []byte) error {
	*t = AchievementStepCompleteRewardType(string(text))
	return nil
}


// AchievementAbility 枚举类型定义
type AchievementAbility string

const (
	AchievementAbility_NONE AchievementAbility = "none"
	AchievementAbility_ATTACK_POWER_CREATURE_MIN_MAX AchievementAbility = "attack-power-creature-min-max"
	AchievementAbility_ATTACK_HIT_VALUE AchievementAbility = "attack-hit-value"
	AchievementAbility_ATTACK_PIERCE_VALUE AchievementAbility = "attack-pierce-value"
	AchievementAbility_ATTACK_DAMAGE_MODIFY_DIFF AchievementAbility = "attack-damage-modify-diff"
	AchievementAbility_MAX_HP AchievementAbility = "max-hp"
	AchievementAbility_DEFEND_POWER_CREATURE_VALUE AchievementAbility = "defend-power-creature-value"
	AchievementAbility_DEFEND_DODGE_VALUE AchievementAbility = "defend-dodge-value"
	AchievementAbility_DEFEND_PARRY_VALUE AchievementAbility = "defend-parry-value"
	AchievementAbility_DEFEND_DAMAGE_MODIFY_DIFF AchievementAbility = "defend-damage-modify-diff"
)

func (t *AchievementAbility) UnmarshalText(text []byte) error {
	*t = AchievementAbility(string(text))
	return nil
}


// AchievementCompletedEffectCategory 枚举类型定义
type AchievementCompletedEffectCategory string

const (
	AchievementCompletedEffectCategory_0 AchievementCompletedEffectCategory = "0"
	AchievementCompletedEffectCategory_1 AchievementCompletedEffectCategory = "1"
	AchievementCompletedEffectCategory_2 AchievementCompletedEffectCategory = "2"
	AchievementCompletedEffectCategory_3 AchievementCompletedEffectCategory = "3"
	AchievementCompletedEffectCategory_4 AchievementCompletedEffectCategory = "4"
	AchievementCompletedEffectCategory_5 AchievementCompletedEffectCategory = "5"
	AchievementCompletedEffectCategory_6 AchievementCompletedEffectCategory = "6"
)

func (t *AchievementCompletedEffectCategory) UnmarshalText(text []byte) error {
	*t = AchievementCompletedEffectCategory(string(text))
	return nil
}


// AchievementCategory1 枚举类型定义
type AchievementCategory1 string

const (
	AchievementCategory1_NONE AchievementCategory1 = "none"
	AchievementCategory1_GROWTH AchievementCategory1 = "growth"
	AchievementCategory1_ITEM AchievementCategory1 = "item"
	AchievementCategory1_COMBAT AchievementCategory1 = "combat"
	AchievementCategory1_ECONOMY AchievementCategory1 = "economy"
	AchievementCategory1_COMMUNITY AchievementCategory1 = "community"
)

func (t *AchievementCategory1) UnmarshalText(text []byte) error {
	*t = AchievementCategory1(string(text))
	return nil
}


// AchievementCategory2 枚举类型定义
type AchievementCategory2 string

const (
	AchievementCategory2_NONE AchievementCategory2 = "none"
	AchievementCategory2_LEVEL_UP AchievementCategory2 = "level-up"
	AchievementCategory2_QUEST AchievementCategory2 = "quest"
	AchievementCategory2_ACQUIRE_SKILL AchievementCategory2 = "acquire-skill"
	AchievementCategory2_CONSUMABLE AchievementCategory2 = "consumable"
	AchievementCategory2_COLLECT AchievementCategory2 = "collect"
	AchievementCategory2_GROWTH AchievementCategory2 = "growth"
	AchievementCategory2_DECOMPOSE AchievementCategory2 = "decompose"
	AchievementCategory2_REPAIR AchievementCategory2 = "repair"
	AchievementCategory2_EQUIP_GEM AchievementCategory2 = "equip-gem"
	AchievementCategory2_ATTACH_GEM AchievementCategory2 = "attach-gem"
	AchievementCategory2_DUNGEON AchievementCategory2 = "dungeon"
	AchievementCategory2_FACTION AchievementCategory2 = "faction"
	AchievementCategory2_ETC AchievementCategory2 = "etc"
	AchievementCategory2_AUCTION AchievementCategory2 = "auction"
	AchievementCategory2_PRODUCTION AchievementCategory2 = "production"
	AchievementCategory2_SOCIAL_ACTION AchievementCategory2 = "social-action"
	AchievementCategory2_PICTURE AchievementCategory2 = "picture"
	AchievementCategory2_EVENT AchievementCategory2 = "event"
)

func (t *AchievementCategory2) UnmarshalText(text []byte) error {
	*t = AchievementCategory2(string(text))
	return nil
}

