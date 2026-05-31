package handlers

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"bnszs-data/models/game"
	"bnszs-data/services"
	"bnszs-data/templates"

	"github.com/gorilla/mux"
)

type ItemHandler struct {
	gameData *GameData
}

// 创建物品处理器
func NewItemHandler(gameData *GameData) *ItemHandler {
	return &ItemHandler{
		gameData: gameData,
	}
}

// 处理物品列表请求
func (h *ItemHandler) HandleItems(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	// 获取分页和排序信息
	search := query.Get("search")
	page := SafeAtoi(query.Get("page"), 1)
	limit := SafeAtoi(query.Get("limit"), 20)
	offset := (page - 1) * limit
	sort := query.Get("sort")
	sortDesc := query.Get("sortDesc") == "true"

	// 查询数据
	qb := services.NewQuery(GetTable[game.Item](h.gameData, "items"))
	if search != "" {
		qb = qb.OrLike([]string{"Alias", "Name2"}, search)
	}

	// 应用排序和分页
	if sort != "" {
		qb = qb.Order(sort, sortDesc)
	}

	qb = qb.Limit(limit).Offset(offset).
		Preload("Name2").
		Select("Id", "Name2", "ItemGrade") // 限制返回的字段
	qb = services.WithReferences(qb, GetTable[game.Text](h.gameData, "texts"))

	// 获取符合搜索条件的总数
	total := qb.Count()

	// 执行查询并返回过滤后的结果
	items := qb.FindMap()

	// 返回结果
	result := map[string]interface{}{
		"success": true,
		"data":    items,
		"total":   total,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// 处理静态物品详情页面请求
func (h *ItemHandler) HandleItemDetail(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		http.Error(w, "请求参数无效", http.StatusBadRequest)
		return
	}

	// 使用查询构建器查找特定ID的物品，并预加载Name2字段
	qb := services.NewQuery(GetTable[game.Item](h.gameData, "items"))
	qb = qb.Eq("Id", int32(id)).
		Preload("Name2")
	qb = services.WithReferences(qb, GetTable[game.Text](h.gameData, "texts"))

	// 执行查询
	items := qb.Find()

	if len(items) == 0 {
		http.Error(w, "未找到物品", http.StatusNotFound)
		return
	}

	// 使用内嵌模板
	tmpl, err := template.New("item.html").Parse(templates.ItemHTML)
	if err != nil {
		log.Printf("解析模板失败: %v", err)
		http.Error(w, "服务器内部错误", http.StatusInternalServerError)
		return
	}

	// 执行模板
	err = tmpl.Execute(w, map[string]interface{}{
		"item": items[0],
	})
	if err != nil {
		log.Printf("执行模板失败: %v", err)
		http.Error(w, "服务器内部错误", http.StatusInternalServerError)
		return
	}
}
