using BnsDataWeb.Services;
using Microsoft.AspNetCore.Mvc;
using Xylia.Preview.Common.Extension;
using Xylia.Preview.Data.Common.DataStruct;
using Xylia.Preview.Data.Models;
using Xylia.Preview.Data.Models.Sequence;

namespace BnsDataWeb.Controllers;

public class EquipmentGuideController(GameDataService gameData) : Controller
{
    [HttpGet("/equipment")]
    public IActionResult Index() => View();

    [HttpGet("/api/equipment/graph")]
    public IActionResult GetGraph([FromQuery] string type, [FromQuery] string? job = null)
    {
        var nodes = gameData.GetEquipmentGraphNodes(type);
        var edges = gameData.GetEquipmentGraphEdges(type);

        if (!nodes.Any())
            return Json(new { success = false, error = $"未找到装备类型数据，装备类型: {type}" });

        var resultNodes = new List<object>();
        var resultEdges = new List<object>();

        foreach (var node in nodes)
        {
            foreach (var item in node.Items)
            {
                resultNodes.Add(new
                {
                    id = item.Name,
                    name = item.ItemName,
                    row = node.Row,
                    column = node.Column,
                    nodeType = node.NodeType,
                    growthCategory = node.GrowthCategory,
                    icon = item.IconName
                });
            }
        }

        foreach (var edge in edges)
        {
            resultEdges.Add(new
            {
                startItemId = edge.StartItem,
                endItemId = edge.EndItem,
                edgeType = edge.EdgeType,
                successProbability = edge.SuccessProbability,
                hasArrow = edge.HasArrow
            });
        }

        return Json(new { success = true, nodes = resultNodes, edges = resultEdges });
    }

    [HttpGet("/api/equipment/item")]
    public IActionResult GetItemDetail([FromQuery] string name)
    {
        var record = gameData.GetRecord("item", name);
        if (record == null) return Json(new { success = false, error = "未找到物品" });

        var item = record.To<Item>();
        return Json(new
        {
            success = true,
            data = new
            {
                name = item.ItemNameOnly,
                grade = item.ItemGrade.ToString(),
                icon = item.FrontIcon?.GetRef().IconTextureRef.ToString(),
                description = item.AcquireRoute
            }
        });
    }

    [HttpGet("/api/equipment/types")]
    public IActionResult GetEquipTypes()
    {
        var types = new[]
        {
            new { key = "Weapon", name = "武器" },
            new { key = "Necklace", name = "项链" },
            new { key = "Earring", name = "耳环" },
            new { key = "Ring", name = "戒指" },
            new { key = "Bracelet", name = "手镯" },
            new { key = "Belt", name = "腰带" },
            new { key = "Gloves", name = "手套" },
            new { key = "Soul", name = "灵魂石" },
            new { key = "Pet1", name = "宠物" },
            new { key = "Soul2", name = "灵魂石2" },
            new { key = "Nova", name = "新星" }
        };

        return Json(new { success = true, types });
    }
}