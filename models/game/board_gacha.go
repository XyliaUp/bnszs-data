package game

import (
	"bnszs-data/models"
)

// BoardGacha 模型
type BoardGacha struct {
	models.Record
	SquareMatrixN                    int8 `bns:"square-matrix-n;required:true;min:1;max:10" json:"square-matrix-n" xml:"square-matrix-n,attr"`
	RoundDuration                    int16 `bns:"round-duration;required:true;min:1;max:720" json:"round-duration" xml:"round-duration,attr"`
	SelectPositionEnable             bool `bns:"select-position-enable;required:true;max:0" json:"select-position-enable" xml:"select-position-enable,attr"`
	ParticipationCountPerCharacter   int16 `bns:"participation-count-per-character;required:true;min:1;max:100" json:"participation-count-per-character" xml:"participation-count-per-character,attr"`
	ResultTopRankCount               int8 `bns:"result-top-rank-count;required:true;min:1;max:10" json:"result-top-rank-count" xml:"result-top-rank-count,attr"`
	TopRankHistoryCount              int8 `bns:"top-rank-history-count;required:true;min:1;max:30" json:"top-rank-history-count" xml:"top-rank-history-count,attr"`
	CostItem                         string `bns:"cost-item;max:0" json:"cost-item" xml:"cost-item,attr"`
	CostItemCount                    int16 `bns:"cost-item-count;min:-32768;max:32767;default:0" json:"cost-item-count" xml:"cost-item-count,attr"`
	InstantPaymentEnable             bool `bns:"instant-payment-enable;max:0;default:n" json:"instant-payment-enable" xml:"instant-payment-enable,attr"`
	InstantPaymentItem               string `bns:"instant-payment-item;max:0" json:"instant-payment-item" xml:"instant-payment-item,attr"`
	BoardImagePlayer                 string `bns:"board-image-player;max:128;default:00047888.BordGacha_Disable" json:"board-image-player" xml:"board-image-player,attr"`
	BoardImageOtherPc                string `bns:"board-image-other-pc;max:128;default:00047888.BordGacha_Disable" json:"board-image-other-pc" xml:"board-image-other-pc,attr"`
	BoardImageSpecial                string `bns:"board-image-special;max:128;default:00047888.BordGacha_Disable" json:"board-image-special" xml:"board-image-special,attr"`
	BoardImageFirst                  string `bns:"board-image-first;max:128;default:00047888.BordGacha_Disable" json:"board-image-first" xml:"board-image-first,attr"`
	BoardImageSecond                 string `bns:"board-image-second;max:128;default:00047888.BordGacha_Disable" json:"board-image-second" xml:"board-image-second,attr"`
	BoardImageThird                  string `bns:"board-image-third;max:128;default:00047888.BordGacha_Disable" json:"board-image-third" xml:"board-image-third,attr"`
	BoardImageLuckyLine              string `bns:"board-image-lucky-line;max:128;default:00047888.BordGacha_Disable" json:"board-image-lucky-line" xml:"board-image-lucky-line,attr"`
	EffectNumberSelect               string `bns:"effect-number-select;max:128;default:00027869.UI_BoardGarcha_smallbox" json:"effect-number-select" xml:"effect-number-select,attr"`
	EffectNumberRecieve              string `bns:"effect-number-recieve;max:128;default:00027869.UI_BoardGarcha_Loop" json:"effect-number-recieve" xml:"effect-number-recieve,attr"`
	EffectTimeEnd                    string `bns:"effect-time-end;max:128;default:00027869.UI_BoardGarcha_timebox" json:"effect-time-end" xml:"effect-time-end,attr"`
	EffectResultConfirmButton        string `bns:"effect-result-confirm-button;max:128;default:00027869.UI_BoardGarcha_checkbox" json:"effect-result-confirm-button" xml:"effect-result-confirm-button,attr"`
	EffectResultRecieveRewardWindow  string `bns:"effect-result-recieve-reward-window;max:128;default:00027869.UI_BoardGarcha_ItemGet" json:"effect-result-recieve-reward-window" xml:"effect-result-recieve-reward-window,attr"`
	EffectResultRewardLucky          string `bns:"effect-result-reward-lucky;max:128;default:00027869.UI_BoardGarcha_Luckyloop" json:"effect-result-reward-lucky" xml:"effect-result-reward-lucky,attr"`
	EffectResultRewardSpecial        string `bns:"effect-result-reward-special;max:128;default:00027869.UI_BoardGarcha_Luckyloop" json:"effect-result-reward-special" xml:"effect-result-reward-special,attr"`
	EffectResultRewardFirst          string `bns:"effect-result-reward-first;max:128;default:00027869.UI_BoardGarcha_Luckyloop" json:"effect-result-reward-first" xml:"effect-result-reward-first,attr"`
	EffectResultRewardSecond         string `bns:"effect-result-reward-second;max:128;default:00027869.UI_BoardGarcha_Luckyloop" json:"effect-result-reward-second" xml:"effect-result-reward-second,attr"`
	EffectResultRewardThird          string `bns:"effect-result-reward-third;max:128;default:00027869.UI_BoardGarcha_Luckyloop" json:"effect-result-reward-third" xml:"effect-result-reward-third,attr"`
	EffectProgressBarEdge            string `bns:"effect-progress-bar-edge;max:128;default:00027869.UI_BoardGarcha_Luckyloop" json:"effect-progress-bar-edge" xml:"effect-progress-bar-edge,attr"`
	EffectProgressBarEnd             string `bns:"effect-progress-bar-end;max:128;default:00027869.UI_BoardGarcha_Luckyloop" json:"effect-progress-bar-end" xml:"effect-progress-bar-end,attr"`
	FontFirstListMyName              string `bns:"font-first-list-my-name;max:128;default:00008130.UI.Over_14" json:"font-first-list-my-name" xml:"font-first-list-my-name,attr"`
	FontFirstListOtherName           string `bns:"font-first-list-other-name;max:128;default:00008130.UI.Over_14" json:"font-first-list-other-name" xml:"font-first-list-other-name,attr"`
	FontDrawRewardListItemName       string `bns:"font-draw-reward-list-item-name;max:128;default:00008130.UI.Over_14" json:"font-draw-reward-list-item-name" xml:"font-draw-reward-list-item-name,attr"`
	FontRecieveRewardListItemName    string `bns:"font-recieve-reward-list-item-name;max:128;default:00008130.UI.Over_14" json:"font-recieve-reward-list-item-name" xml:"font-recieve-reward-list-item-name,attr"`
}

// 指定表名
func (BoardGacha) TableName() string {
	return "BoardGachaData.xml"
}

// 指定版本
func (BoardGacha) TableVersion() string {
	return "0.6"
}

