using BnsDataWeb.Services;
using Microsoft.AspNetCore.Mvc;
using Microsoft.AspNetCore.OutputCaching;
using Xylia.Preview.Data.Common.Abstractions;
using Xylia.Preview.Data.Common.DataStruct;

namespace BnsDataWeb.Controllers;
public class ItemController(GameDataService gameData) : Controller
{
	[HttpGet("/item")]
	public IActionResult Index() => View();

	[HttpGet("/api/item/items")]
	[OutputCache(Duration = Constants.OneHour)]
	public IActionResult GetItems(
		[FromQuery] string? job = null,
		[FromQuery] string? category = null,
		[FromQuery] string? search = null,
		[FromQuery] int page = 1,
		[FromQuery] int limit = 50)
	{
		var query = gameData.QueryRecords("item", r =>
		{
			// check category
			if (!string.IsNullOrWhiteSpace(category))
			{
				if (r.Get<string>("equip-type") != category) return false;
			}

			// check search rule
			if (!string.IsNullOrWhiteSpace(search))
			{
				var name = r.Get<IElement>("name2")?.Get<string>("text");
				if (name is null || !name.Contains(search, StringComparison.OrdinalIgnoreCase)) return false;
			}

			return true;
		}).ToList();

		limit = Math.Clamp(limit, 1, 50);
		var total = query.Count;
		var items = query
			.Skip((page - 1) * limit)
			.Take(limit)
			.Select(r => new
			{
				id = r.Get<int>("id"),
				name = r.Get<IElement>("name2"),
				grade = r.Get<sbyte?>("item-grade"),
			});

		return Json(new { success = true, data = items, total });
	}

	[HttpGet("/api/item/item")]
	[OutputCache(Duration = Constants.OneHour)]
	public IActionResult GetItemDetail([FromQuery] int id, [FromQuery] int level = 1)
	{
		var record = gameData.GetRecord("item", new Ref(id, level));
		if (record == null) return Json(new { success = false, error = "未找到物品" });

		return Json(new { success = true, data = record });
	}

	public static object ConvertItem(IElement record, short count) => new
	{
		id = record.Get<int>("id"),
		name = record.Get<IElement>("name2"),
		grade = record.Get<sbyte>("item-grade"),
		count,
	};
}
