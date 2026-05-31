package handlers

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"

	"bnszs-data/models/game"
	"bnszs-data/services"
	"bnszs-data/templates"

	"github.com/gorilla/mux"
)

// WorldAccountCardHandler 卡片处理器
type WorldAccountCardHandler struct {
	gameData *GameData
}

// NewWorldAccountCardHandler 创建卡片处理器
func NewWorldAccountCardHandler(gameData *GameData) *WorldAccountCardHandler {
	return &WorldAccountCardHandler{
		gameData: gameData,
	}
}

// 处理图画集数据请求
func (h *WorldAccountCardHandler) HandleWorldAccountCardCollections(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	// 获取分页和排序信息
	search := query.Get("search")
	page := SafeAtoi(query.Get("page"), 1)
	limit := SafeAtoi(query.Get("limit"), 20)
	offset := (page - 1) * limit
	sort := query.Get("sort")
	sortDesc := query.Get("sortDesc") == "true"

	// 查询数据
	qb := services.NewQuery(GetTable[game.WorldAccountCardCollection](h.gameData, "world-account-card-collection"))
	qb = qb.Preload("CollectionName")
	if search != "" {
		qb = qb.OrLike([]string{"Alias", "CollectionName"}, search)
	}

	// 应用排序和分页
	if sort != "" {
		qb = qb.Order(sort, sortDesc)
	}

	qb = qb.Limit(limit).Offset(offset)
	qb = services.WithReferences(qb, GetTable[game.Text](h.gameData, "texts"))

	// 获取符合搜索条件的总数
	total := qb.Count()

	// 执行查询并返回结果
	collections := qb.FindMap()

	// 返回结果
	result := map[string]interface{}{
		"success": true,
		"data":    collections,
		"total":   total,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// 提供世界账号卡片详情页面
func (h *WorldAccountCardHandler) HandleWorldAccountCardDetail(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 16)
	if err != nil {
		http.Error(w, "请求参数无效", http.StatusBadRequest)
		return
	}

	// 查询特定ID的卡片
	qb := services.NewQuery(GetTable[game.WorldAccountCard](h.gameData, "world-account-card"))
	qb = qb.Eq("Id", int16(id))
	qb = services.WithReferences(qb, GetTable[game.Text](h.gameData, "texts"))

	// 执行查询
	cards := qb.Find()

	if len(cards) == 0 {
		http.Error(w, "未找到卡片", http.StatusNotFound)
		return
	}

	// 使用内嵌模板
	tmpl, err := template.New("world_account_card.html").Parse(templates.WorldAccountCardHTML)
	if err != nil {
		http.Error(w, "加载模板失败", http.StatusInternalServerError)
		return
	}

	// 渲染模板
	data := map[string]interface{}{
		"card": cards[0],
	}
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "渲染模板失败", http.StatusInternalServerError)
		return
	}
}
