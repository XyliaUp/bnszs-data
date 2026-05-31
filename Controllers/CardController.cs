using BnsDataWeb.Services;
using Microsoft.AspNetCore.Mvc;
using Microsoft.AspNetCore.OutputCaching;

namespace BnsDataWeb.Controllers;
public class CardController(GameDataService gameData) : Controller
{
	public IActionResult Index() => View();

	[HttpGet("/api/card/collections")]
	[OutputCache(Duration = Constants.OneHour)]
	public IActionResult GetCardCollections(
		[FromQuery] string? search = null,
		[FromQuery] int? season = null,
		[FromQuery] int page = 1,
		[FromQuery] int limit = 20)
	{
		var query = gameData.QueryRecords("world-account-card-collection", r =>
		{
			if (r.Get<bool>("can-not-used")) return false;

			if (season.HasValue && r.Get<short>("collection-season") != season.Value) return false;

			if (!string.IsNullOrWhiteSpace(search))
			{
				var name = r.Get<string>("collection-name");
				return (name != null && name.Contains(search, StringComparison.OrdinalIgnoreCase));
			}

			return true;
		}).ToList();

		limit = Math.Clamp(limit, 1, 20);
		var total = query.Count;
		var data = query
			.Skip((page - 1) * limit)
			.Take(limit);

		return Json(new { success = true, data, total });
	}
}
