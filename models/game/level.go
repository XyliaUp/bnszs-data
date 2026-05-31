package game

import (
	"bnszs-data/models"
)

// Level 模型
type Level struct {
	models.Record
	Level                                              int8 `bns:"level;key:true;required:true;min:1;max:100" json:"level" xml:"level,attr"`
	Exp                                                int32 `bns:"exp;required:true;max:2000000000" json:"exp" xml:"exp,attr"`
	ExpBoost                                           []int32 `bns:"exp-boost;repeat:3;max:100000000;default:0" json:"exp-boost" xml:"exp-boost,attr"`
	ExpBoostRechargeTime                               []int32 `bns:"exp-boost-recharge-time;repeat:3;default:0" json:"exp-boost-recharge-time" xml:"exp-boost-recharge-time,attr"`
	DefaultFactionScoreAcquireLevel                    int8 `bns:"default-faction-score-acquire-level;required:true;min:1;max:100" json:"default-faction-score-acquire-level" xml:"default-faction-score-acquire-level,attr"`
	HalfFactionScoreAcquireLevel                       int8 `bns:"half-faction-score-acquire-level;required:true;min:1;max:100" json:"half-faction-score-acquire-level" xml:"half-faction-score-acquire-level,attr"`
	DuelDeathMatch1vs1WinExp                           int32 `bns:"duel-death-match-1vs1-win-exp;default:0" json:"duel-death-match-1vs1-win-exp" xml:"duel-death-match-1vs1-win-exp,attr"`
	DuelDeathMatch1vs1LoseDrawExp                      int32 `bns:"duel-death-match-1vs1-lose-draw-exp;default:0" json:"duel-death-match-1vs1-lose-draw-exp" xml:"duel-death-match-1vs1-lose-draw-exp,attr"`
	DuelDeathMatch1vs1WinDuelPoint                     int32 `bns:"duel-death-match-1vs1-win-duel-point;default:0" json:"duel-death-match-1vs1-win-duel-point" xml:"duel-death-match-1vs1-win-duel-point,attr"`
	DuelDeathMatch1vs1LoseDrawDuelPoint                int32 `bns:"duel-death-match-1vs1-lose-draw-duel-point;default:0" json:"duel-death-match-1vs1-lose-draw-duel-point" xml:"duel-death-match-1vs1-lose-draw-duel-point,attr"`
	DuelTagMatch3vs3WinExp                             int32 `bns:"duel-tag-match-3vs3-win-exp;default:0" json:"duel-tag-match-3vs3-win-exp" xml:"duel-tag-match-3vs3-win-exp,attr"`
	DuelTagMatch3vs3LoseDrawExp                        int32 `bns:"duel-tag-match-3vs3-lose-draw-exp;default:0" json:"duel-tag-match-3vs3-lose-draw-exp" xml:"duel-tag-match-3vs3-lose-draw-exp,attr"`
	DuelTagMatch3vs3WinDuelPoint                       int32 `bns:"duel-tag-match-3vs3-win-duel-point;default:0" json:"duel-tag-match-3vs3-win-duel-point" xml:"duel-tag-match-3vs3-win-duel-point,attr"`
	DuelTagMatch3vs3LoseDrawDuelPoint                  int32 `bns:"duel-tag-match-3vs3-lose-draw-duel-point;default:0" json:"duel-tag-match-3vs3-lose-draw-duel-point" xml:"duel-tag-match-3vs3-lose-draw-duel-point,attr"`
	PartyBattleOccupationWarWinExp                     int32 `bns:"party-battle-occupation-war-win-exp;default:0" json:"party-battle-occupation-war-win-exp" xml:"party-battle-occupation-war-win-exp,attr"`
	PartyBattleOccupationWarLoseDrawExp                int32 `bns:"party-battle-occupation-war-lose-draw-exp;default:0" json:"party-battle-occupation-war-lose-draw-exp" xml:"party-battle-occupation-war-lose-draw-exp,attr"`
	PartyBattleOccupationWarWinPartyBattlePoint        int32 `bns:"party-battle-occupation-war-win-party-battle-point;default:0" json:"party-battle-occupation-war-win-party-battle-point" xml:"party-battle-occupation-war-win-party-battle-point,attr"`
	PartyBattleOccupationWarLoseDrawPartyBattlePoint   int32 `bns:"party-battle-occupation-war-lose-draw-party-battle-point;default:0" json:"party-battle-occupation-war-lose-draw-party-battle-point" xml:"party-battle-occupation-war-lose-draw-party-battle-point,attr"`
	PartyBattleCaptureTheFlagWinExp                    int32 `bns:"party-battle-capture-the-flag-win-exp;default:0" json:"party-battle-capture-the-flag-win-exp" xml:"party-battle-capture-the-flag-win-exp,attr"`
	PartyBattleCaptureTheFlagLoseDrawExp               int32 `bns:"party-battle-capture-the-flag-lose-draw-exp;default:0" json:"party-battle-capture-the-flag-lose-draw-exp" xml:"party-battle-capture-the-flag-lose-draw-exp,attr"`
	PartyBattleCaptureTheFlagWinPartyBattlePoint       int32 `bns:"party-battle-capture-the-flag-win-party-battle-point;default:0" json:"party-battle-capture-the-flag-win-party-battle-point" xml:"party-battle-capture-the-flag-win-party-battle-point,attr"`
	PartyBattleCaptureTheFlagLoseDrawPartyBattlePoint  int32 `bns:"party-battle-capture-the-flag-lose-draw-party-battle-point;default:0" json:"party-battle-capture-the-flag-lose-draw-party-battle-point" xml:"party-battle-capture-the-flag-lose-draw-party-battle-point,attr"`
	PartyBattleLeadTheBallWinExp                       int32 `bns:"party-battle-lead-the-ball-win-exp;default:0" json:"party-battle-lead-the-ball-win-exp" xml:"party-battle-lead-the-ball-win-exp,attr"`
	PartyBattleLeadTheBallLoseDrawExp                  int32 `bns:"party-battle-lead-the-ball-lose-draw-exp;default:0" json:"party-battle-lead-the-ball-lose-draw-exp" xml:"party-battle-lead-the-ball-lose-draw-exp,attr"`
	PartyBattleLeadTheBallWinPartyBattlePoint          int32 `bns:"party-battle-lead-the-ball-win-party-battle-point;default:0" json:"party-battle-lead-the-ball-win-party-battle-point" xml:"party-battle-lead-the-ball-win-party-battle-point,attr"`
	PartyBattleLeadTheBallLoseDrawPartyBattlePoint     int32 `bns:"party-battle-lead-the-ball-lose-draw-party-battle-point;default:0" json:"party-battle-lead-the-ball-lose-draw-party-battle-point" xml:"party-battle-lead-the-ball-lose-draw-party-battle-point,attr"`
	ExpBoostSum                                        []int32 `bns:"exp-boost-sum;repeat:3;min:-2147483647;default:0" json:"exp-boost-sum" xml:"exp-boost-sum,attr"`
	ExpressCost                                        int32 `bns:"express-cost;min:-2147483647;default:0" json:"express-cost" xml:"express-cost,attr"`
	TencentVitalityMax                                 []int32 `bns:"tencent-vitality-max;repeat:4;max:100000000;default:0" json:"tencent-vitality-max" xml:"tencent-vitality-max,attr"`
	LevelGuidePath                                     string `bns:"level-guide-path;max:100" json:"level-guide-path" xml:"level-guide-path,attr"`
	ExceedLevelQuest                                   string `bns:"exceed-level-quest;max:0" json:"exceed-level-quest" xml:"exceed-level-quest,attr"`
	ExceedLevelNextLevel                               int8 `bns:"exceed-level-next-level;min:-128;max:127;default:0" json:"exceed-level-next-level" xml:"exceed-level-next-level,attr"`
	TeleportPriceLevelWeight                           int16 `bns:"teleport-price-level-weight;max:10000;default:100" json:"teleport-price-level-weight" xml:"teleport-price-level-weight,attr"`
}

// 指定表名
func (Level) TableName() string {
	return "LevelData.xml"
}

// 指定版本
func (Level) TableVersion() string {
	return "3.0"
}

