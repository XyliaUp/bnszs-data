using BnsDataWeb.Services;
using Microsoft.AspNetCore.Mvc;
using Microsoft.AspNetCore.OutputCaching;
using Xylia.Preview.Data.Common.Abstractions;
using Xylia.Preview.Data.Common.DataStruct;

namespace BnsDataWeb.Controllers;
public class SoulBoostController(GameDataService gameData) : Controller
{
	public IActionResult Index() => View();

	[HttpGet("/api/soulboost/seasons")]
	[OutputCache(Duration = Constants.OneHour)]
	public IActionResult GetSeasons([FromQuery] bool showExpired = false)
	{
		var seasons = gameData.QueryRecords("soulboost-season", r =>
		{
			return showExpired || r.Get<TimeUniversal>("end-time") > DateTime.Now;
		}).Reverse();

		return Json(new { success = true, data = seasons });
	}

	[HttpGet("/api/soulboost/season/{id:int}")]
	[OutputCache(Duration = Constants.OneHour)]
	public IActionResult GetSeasonDetail(int id)
	{
		var season = gameData.GetRecord("soulboost-season", new Ref(id));
		if (season == null) return Json(new { success = false });

		var evt = season.Get<IElement>("soul-boost-event");
		if (evt == null) return Json(new { success = false });

		var grades = new List<object>();
		for (int i = 1; i <= 100; i++)
		{
			var GradePoint = evt.Get<int>("grade-point-" + i);
			if (GradePoint == 0) break;

			var gradeReward = ConvertRewards(evt.Get<IElement>("grade-reward-" + i));
			var bmGradeReward = ConvertRewards(evt.Get<IElement>("bm-grade-reward-" + i));

			grades.Add(new
			{
				point = GradePoint,
				gradeReward,
				bmGradeReward,
			});
		}

		var steps = new List<object>();
		for (int i = 1; i <= 40; i++)
		{
			var step = evt.Get<IElement>("mission-step-" + i);
			if (step == null) continue;

			var tasks = new List<object>();
			var taskAliases = step.Get<object[]>("mission-task") ?? [];
			foreach (var taskAlias in taskAliases)
			{
				var taskStr = taskAlias?.ToString();
				if (string.IsNullOrEmpty(taskStr)) continue;
				var task = gameData.GetRecord("soulboost-mission-task", taskStr);
				if (task == null) continue;

				tasks.Add(new
				{
					name = task.Get<IElement>("name-text"),
					description = task.Get<IElement>("description-text"),
					point = task.Get<int>("mission-point"),
					goalCount = task.Get<long>("goal-count"),
					repeatMax = task.Get<long>("mission-task-repeat-max-count"),
				});
			}

			steps.Add(new
			{
				stepNumber = step.Get<sbyte>("step-number"),
				name = step.Get<IElement>("name-text")?.Get<string>("text") ?? $"步骤 {i}",
				tasks,
			});
		}

		return Json(new
		{
			success = true,
			data = new
			{
				name = season.Get<IElement>("season-name-text"),
				startTime = season.Get<string>("start-time"),
				endTime = season.Get<string>("end-time"),
				maxPoint = evt.Get<int>("max-point"),
				grades,
				steps,
			},
		});
	}

	public static List<object> ConvertRewards(IElement? record)
	{
		var items = new List<object>();
		if (record == null) return items;

		for (int i = 1; i <= 10; i++)
		{
			var item = record.Get<IElement>("item-" + i);
			if (item == null) break;

			var count = record.Get<short>("item-count-" + i);
			items.Add(ItemController.ConvertItem(item, count));
		}

		return items;
	}
}
