using CUE4Parse.Compression;
using Xylia.Preview.Common.Extension;
using Xylia.Preview.Data.Client;
using Xylia.Preview.Data.Common.Abstractions;
using Xylia.Preview.Data.Common.DataStruct;
using Xylia.Preview.Data.Engine.BinData.Models;
using Xylia.Preview.Data.Engine.DatData;
using Xylia.Preview.Data.Engine.Definitions;
using Xylia.Preview.Data.Models;
using Xylia.Preview.Data.Models.Sequence;

namespace BnsDataWeb.Services;
public sealed class GameDataService : IRecordResolver, IDisposable
{
	private BnsDatabase? _database;
	private SqliteCacheService? _cache;
	public SqliteCacheService? Cache => _cache;

	public void Initialize(string dataPath, string definitionPath, string? cacheDir)
	{
		var directory = new DirectoryInfo(dataPath);
		var provider = DefaultProvider.Load(directory);

		DatafileDefinition definition;
		if (Directory.Exists(definitionPath))
		{
			definition = new DefaultDatafileDefinition(definitionPath);
		}
		else
		{
			var stream = File.OpenRead(definitionPath);
			definition = new CompressDatafileDefinition(Path.GetFileName(definitionPath), stream, CompressionMethod.Gzip);
		}

		_database = new BnsDatabase(provider, definition);
		_database.Initialize();

		if (!string.IsNullOrEmpty(cacheDir))
		{
			var dbFileName = $"gamedata_{provider.CreatedAt.Ticks}.db";
			var dbPath = Path.Combine(cacheDir, dbFileName);
			_cache = new SqliteCacheService(dbPath);
			_cache.Initialize();
			_cache.SetHeader("name", provider.Name);
			_cache.SetHeader("time", provider.CreatedAt);
			_cache.SetHeader("table", provider.Tables.Count);
		}
	}

	public IElement? GetRecord(string tableName, Ref key)
	{
		if (_cache != null)
		{
			var definition = _database?.GetTableDefinition(tableName);
			var cached = _cache.GetRecord(tableName, key, definition, this);
			if (cached != null) return cached;
		}

		var table = GetTable(tableName);
		var record = table?[key];
		if (record == null) return null;

		_cache?.CacheRecords(tableName, [record]);
		return record.Attributes;
	}

	public IElement? GetRecord(string tableName, string alias)
	{
		var table = GetTable(tableName);
		var record = table?[alias];
		if (record == null) return null;

		_cache?.CacheRecords(tableName, [record]);
		return record.Attributes;
	}

	public IElement? GetRecord(string trefValue)
	{
		var parts = trefValue.Split('.');
		if (parts.Length != 2) return null;
		return GetRecord(parts[0], parts[1]);
	}

	public EPublisher Publisher => EPublisher.ZTX;

private GameDataTable<ItemGraph>? _itemGraphTable;

public GameDataTable<T>? GetTable<T>() where T : ModelElement, new()
{
	if (_database is null) throw new InvalidOperationException("游戏数据服务尚未初始化，请先配置数据路径");
	return _database.Provider.GetTable<T>();
}

private List<EquipmentGraphNode> _equipmentGraphNodes;
private List<EquipmentGraphEdge> _equipmentGraphEdges;

public List<EquipmentGraphNode> GetEquipmentGraphNodes(string type)
{
	System.Console.WriteLine($"GetEquipmentGraphNodes called with type: {type}");
	LoadEquipmentGraphData();
	var equipType = type.To<EquipType>();
	System.Console.WriteLine($"Parsed EquipType: {equipType}, total nodes: {_equipmentGraphNodes.Count}");
	var filtered = _equipmentGraphNodes.Where(n => n.EquipmentType == equipType).ToList();
	System.Console.WriteLine($"Filtered nodes count: {filtered.Count}");
	return filtered;
}

public List<EquipmentGraphEdge> GetEquipmentGraphEdges(string type)
{
	LoadEquipmentGraphData();
	return _equipmentGraphEdges.ToList();
}

private void LoadEquipmentGraphData()
{
	if (_equipmentGraphNodes != null) return;

	_equipmentGraphNodes = new List<EquipmentGraphNode>();
	_equipmentGraphEdges = new List<EquipmentGraphEdge>();

	var possiblePaths = new[]
	{
		Path.Combine(Directory.GetCurrentDirectory(), "Data", "ItemGraph", "ItemGraphData.json"),
		Path.Combine(AppDomain.CurrentDomain.BaseDirectory, "Data", "ItemGraph", "ItemGraphData.json"),
		Path.Combine(AppDomain.CurrentDomain.BaseDirectory, "..", "..", "..", "..", "Data", "ItemGraph", "ItemGraphData.json"),
		Path.Combine(Path.GetDirectoryName(System.Reflection.Assembly.GetExecutingAssembly().Location), "Data", "ItemGraph", "ItemGraphData.json")
	};

	string jsonFile = null;
	foreach (var path in possiblePaths)
	{
		var fullPath = Path.GetFullPath(path);
		if (File.Exists(fullPath))
		{
			jsonFile = fullPath;
			break;
		}
	}

	System.Console.WriteLine($"LoadEquipmentGraphData - JSON Path: {jsonFile}, Exists: {jsonFile != null}");
	if (jsonFile == null) return;

	try
	{
		var jsonContent = File.ReadAllText(jsonFile);
		System.Console.WriteLine($"JSON Content Length: {jsonContent.Length}");
		
		var items = System.Text.Json.JsonSerializer.Deserialize<List<EquipmentGraphJson>>(jsonContent);
		System.Console.WriteLine($"Deserialized items count: {items?.Count ?? 0}");
		
		if (items == null)
		{
			System.Console.WriteLine("JSON deserialization returned null");
			return;
		}

		foreach (var item in items)
		{
			if (item.Type == "seed")
			{
				var node = new EquipmentGraphNode();
				node.Row = item.Row;
				node.Column = item.Column;
				node.EquipmentType = ParseEnum<EquipType>(item.EquipmentType);
				node.NodeType = item.NodeType;
				node.GrowthCategory = item.GrowthCategory;

				if (item.SeedItems != null)
				{
					foreach (var itemName in item.SeedItems)
					{
						if (!string.IsNullOrEmpty(itemName))
						{
							var itemRecord = _database.Provider.Tables.GetRecord("item", itemName);
							if (itemRecord != null)
							{
								var itemData = itemRecord.To<Item>();
								node.Items.Add(new EquipmentItemData
								{
									Name = itemName,
									ItemName = itemData.Name,
									IconName = itemData.FrontIcon?.GetRef().IconTextureRef.ToString()
								});
							}
						}
					}
				}

				node.UseImprove = item.UseImprove ?? false;
				node.ImproveSuccessionSeed = item.ImproveSuccessionSeed;

				_equipmentGraphNodes.Add(node);
			}
			else if (item.Type == "edge")
			{
				var edge = new EquipmentGraphEdge();
				edge.EdgeType = item.EdgeType;
				edge.StartItem = item.StartItem;
				edge.EndItem = item.EndItem;

				if (!string.IsNullOrEmpty(item.FeedRecipe))
				{
					var recipeRecord = _database.Provider.Tables.GetRecord("itemtransformrecipe", item.FeedRecipe);
					if (recipeRecord != null)
					{
						var recipe = recipeRecord.To<ItemTransformRecipe>();
						edge.FeedRecipe = new EquipmentRecipeData
						{
							Name = item.FeedRecipe,
							MoneyCost = recipe.MoneyCost
						};
					}
				}

				edge.SuccessProbability = item.SuccessProbability;
				edge.HasArrow = item.HasArrow ?? true;

				_equipmentGraphEdges.Add(edge);
			}
		}
		Console.WriteLine($"Loaded {_equipmentGraphNodes.Count} nodes, {_equipmentGraphEdges.Count} edges");
	}
	catch (Exception ex)
	{
		Console.WriteLine($"Error loading equipment graph: {ex.Message}");
	}
}

private T ParseEnum<T>(string value) where T : struct, Enum
{
	if (!string.IsNullOrEmpty(value) && Enum.TryParse(value, true, out T result))
		return result;
	return default;
}

public class EquipmentGraphNode
{
	public int Row { get; set; }
	public int Column { get; set; }
	public EquipType EquipmentType { get; set; }
	public string NodeType { get; set; }
	public string GrowthCategory { get; set; }
	public List<EquipmentItemData> Items { get; set; } = new List<EquipmentItemData>();
	public bool UseImprove { get; set; }
	public string ImproveSuccessionSeed { get; set; }
}

public class EquipmentGraphEdge
{
	public string EdgeType { get; set; }
	public string StartItem { get; set; }
	public string EndItem { get; set; }
	public EquipmentRecipeData FeedRecipe { get; set; }
	public string SuccessProbability { get; set; }
	public bool HasArrow { get; set; }
}

public class EquipmentItemData
{
	public string Name { get; set; }
	public string ItemName { get; set; }
	public string IconName { get; set; }
}

public class EquipmentRecipeData
{
	public string Name { get; set; }
	public int MoneyCost { get; set; }
}

private class EquipmentGraphJson
{
	[System.Text.Json.Serialization.JsonPropertyName("type")]
	public string Type { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("equipmentType")]
	public string EquipmentType { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("row")]
	public int Row { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("column")]
	public int Column { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("nodeType")]
	public string NodeType { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("growthCategory")]
	public string GrowthCategory { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("seedItems")]
	public List<string> SeedItems { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("seedItemGroup")]
	public string SeedItemGroup { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("useImprove")]
	public bool? UseImprove { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("improveSuccessionSeed")]
	public string ImproveSuccessionSeed { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("edgeType")]
	public string EdgeType { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("startItem")]
	public string StartItem { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("endItem")]
	public string EndItem { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("feedRecipe")]
	public string FeedRecipe { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("successProbability")]
	public string SuccessProbability { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("hasArrow")]
	public bool? HasArrow { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("startOrientation")]
	public string StartOrientation { get; set; }
	[System.Text.Json.Serialization.JsonPropertyName("endOrientation")]
	public string EndOrientation { get; set; }
}

	public IEnumerable<IElement> QueryRecords(string tableName, Func<IElement, bool>? predicate = null)
	{
		var table = GetTable(tableName);
		ArgumentNullException.ThrowIfNull(table);

		var query = table.Records.Select(r => r.Attributes);
		return predicate != null ? query.Where(predicate) : query;
	}

	private Table? GetTable(string name)
	{
		if (_database is null) throw new InvalidOperationException("游戏数据服务尚未初始化，请先配置数据路径");
		return _database.Provider.Tables[name];
	}

	public void Dispose()
	{
		_cache?.Dispose();
		_database?.Dispose();
		_database = null;
		_cache = null;
	}
}