using CUE4Parse.Compression;
using Xylia.Preview.Data.Client;
using Xylia.Preview.Data.Common.Abstractions;
using Xylia.Preview.Data.Common.DataStruct;
using Xylia.Preview.Data.Engine.BinData.Models;
using Xylia.Preview.Data.Engine.DatData;
using Xylia.Preview.Data.Engine.Definitions;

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