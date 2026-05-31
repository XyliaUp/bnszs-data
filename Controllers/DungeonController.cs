using BnsDataWeb.Services;
using Microsoft.AspNetCore.Mvc;
using Microsoft.AspNetCore.OutputCaching;
using Newtonsoft.Json;
using Xylia.Preview.Data.Common.Abstractions;

namespace BnsDataWeb.Controllers;
public class DungeonController(GameDataService gameData) : Controller
{
	public IActionResult Index() => View();

	[HttpGet("/api/dungeon/rewards")]
	[OutputCache(Duration = Constants.OneHour)]
	public IActionResult GetRewards([FromQuery] string? search = null)
	{
		var cacheKey = "dungeon_rewards";
		var result = gameData.Cache?.GetApiResponse<List<DungeonResponse>>(cacheKey);
		if (result is null || result.Count == 0)
		{
			result = [];
			var config = LoadConfig();

			foreach (var dungeon in config)
			{
				var npcEntries = new List<NpcEntry>();

				foreach (var npcCfg in dungeon.Npcs)
				{
					var npc = gameData.GetRecord("npc", npcCfg.Alias);
					if (npc == null) continue;

					var rewards = new List<RewardEntry>();

					var personalReward = npc.Get<IElement>("personal-dropped-pouch-reward");
					if (personalReward != null) rewards.Add(new RewardEntry("personal", personalReward));

					var commonRewardAlias = FixAlias(personalReward?.Get<string>("alias"));
					var commonReward = commonRewardAlias != null
						? gameData.GetRecord("reward", commonRewardAlias)
						: null;
					commonReward ??= npc.Get<IElement>("reward-default");

					if (commonReward != null) rewards.Add(new RewardEntry("common", commonReward));

					for (int d = 1; d <= 3; d++)
					{
						var personal = npc.Get<IElement>($"personal-dropped-pouch-reward-difficulty-type-{d}");
						if (personal != null) rewards.Add(new RewardEntry($"difficulty-{d}-personal", personal));

						var diffCommon = npc.Get<IElement>($"reward-difficulty-type-{d}");
						if (diffCommon == null && personal != null)
						{
							var diffAlias = FixAlias(personal.Get<string>("alias"));
							if (diffAlias != null) diffCommon = gameData.GetRecord("reward", diffAlias);
						}

						if (diffCommon != null) rewards.Add(new RewardEntry($"difficulty-{d}-common", diffCommon));
					}

					npcEntries.Add(new NpcEntry(npcCfg.Alias, npcCfg.Label, npcCfg.Type, rewards));
				}

				if (npcEntries.Count > 0) result.Add(new DungeonResponse(dungeon.Name, npcEntries));
			}

			gameData.Cache?.SetApiResponse(cacheKey, result);
		}

		return Json(new
		{
			success = true,
			data = result.Where(o => string.IsNullOrWhiteSpace(search) ||
				o.Name.Contains(search, StringComparison.OrdinalIgnoreCase))
		});
	}

	private static string? FixAlias(string? alias)
	{
		if (alias == null) return null;
		var idx = alias.LastIndexOf("_personal", StringComparison.OrdinalIgnoreCase);
		return idx > 0 ? alias[..idx] : null;
	}

	private static List<DungeonConfig> LoadConfig()
	{
		var path = Path.Combine(AppContext.BaseDirectory, "RewardConfig.json");
		if (!System.IO.File.Exists(path)) return [];

		var json = System.IO.File.ReadAllText(path);
		return JsonConvert.DeserializeObject<List<DungeonConfig>>(json) ?? [];
	}


	public class DungeonConfig
	{
		public string Name { get; set; } = "";
		public List<NpcConfig> Npcs { get; set; } = [];
		public record NpcConfig(string Alias, string Label, string Type);
	}

	public class DungeonResponse(string name, List<NpcEntry> npcs)
	{
		public string Name { get; set; } = name;
		public List<NpcEntry> Npcs { get; set; } = npcs;
	}

	public class NpcEntry(string alias, string name, string type, List<RewardEntry> rewards)
	{
		public string Alias { get; set; } = alias;
		public string Name { get; set; } = name;
		public string Type { get; set; } = type;
		public List<RewardEntry> Rewards { get; set; } = rewards;
	}

	public record RewardEntry(string Type, object Data);
}