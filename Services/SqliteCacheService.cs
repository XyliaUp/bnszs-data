using Microsoft.Data.Sqlite;
using Newtonsoft.Json;
using System.Collections.Concurrent;
using System.Globalization;
using Xylia.Preview.Data.Common.Abstractions;
using Xylia.Preview.Data.Common.DataStruct;
using Xylia.Preview.Data.Engine.Definitions;
using Xylia.Preview.Data.Models;

namespace BnsDataWeb.Services;

public sealed class SqliteCacheService(string dbPath) : IDisposable
{
	private SqliteConnection? _connection;
	private readonly object _lock = new();
	private readonly ConcurrentDictionary<string, bool> _tableCompleteCache = new();

	public void Initialize()
	{
		Directory.CreateDirectory(Path.GetDirectoryName(dbPath)!);

		_connection = new SqliteConnection($"Data Source={dbPath}");
		_connection.Open();

		using var cmd = _connection.CreateCommand();
		cmd.CommandText = @"
            CREATE TABLE IF NOT EXISTS header (
                key TEXT PRIMARY KEY,
                value TEXT NOT NULL
            );
            CREATE TABLE IF NOT EXISTS table_version (
                name TEXT PRIMARY KEY,
                count INTEGER NOT NULL DEFAULT 0,
                updated_at TEXT NOT NULL
            );
            CREATE TABLE IF NOT EXISTS table_data (
                name TEXT NOT NULL,
                id INTEGER NOT NULL,
                variant INTEGER NOT NULL DEFAULT 0,
                alias TEXT,
                data TEXT NOT NULL,
                PRIMARY KEY (name, id, variant)
            );
            CREATE TABLE IF NOT EXISTS api_cache (
                key TEXT PRIMARY KEY,
                data TEXT NOT NULL,
                created_at TEXT NOT NULL
            );
            CREATE INDEX IF NOT EXISTS idx_table_name ON table_data(name);
            CREATE INDEX IF NOT EXISTS idx_table_alias ON table_data(alias);
        ";
		cmd.ExecuteNonQuery();
	}

	public void SetHeader(string key, object value)
	{
		lock (_lock)
		{
			using var cmd = _connection!.CreateCommand();
			cmd.CommandText = @"
                INSERT OR REPLACE INTO header (key, value)
                VALUES (@key, @value)";
			cmd.Parameters.AddWithValue("@key", key);
			cmd.Parameters.AddWithValue("@value", value?.ToString());
			cmd.ExecuteNonQuery();
		}
	}

	public bool IsTableComplete(string tableName)
	{
		if (_tableCompleteCache.TryGetValue(tableName, out var cached))
			return cached;

		lock (_lock)
		{
			using var cmd = _connection!.CreateCommand();
			cmd.CommandText = @"
                SELECT v.count, (SELECT COUNT(*) FROM table_data d WHERE d.name = @name)
                FROM table_version v WHERE v.name = @name";
			cmd.Parameters.AddWithValue("@name", tableName);

			using var reader = cmd.ExecuteReader();
			if (!reader.Read()) return false;

			var sourceCount = reader.GetInt32(0);
			var cachedCount = reader.GetInt32(1);
			var result = sourceCount > 0 && sourceCount == cachedCount;

			_tableCompleteCache[tableName] = result;
			return result;
		}
	}

	public void CacheRecords(string tableName, IEnumerable<Record> records, int sourceCount = 0)
	{
		lock (_lock)
		{
			using var transaction = _connection!.BeginTransaction();

			try
			{
				foreach (var record in records)
				{
					var json = JsonConvert.SerializeObject(record.Attributes);
					var alias = record.Attributes.Get<string>("alias");
					WriteRecord(tableName, record.PrimaryKey, alias, json, transaction);
				}


				using var metaCmd = _connection.CreateCommand();
				metaCmd.Transaction = transaction;
				metaCmd.CommandText = @"
                    INSERT INTO table_version (name, count, updated_at)
                    VALUES (@name, @count, @at)
                    ON CONFLICT(name) DO UPDATE SET count = @count, updated_at = @at";
				metaCmd.Parameters.AddWithValue("@name", tableName);
				metaCmd.Parameters.AddWithValue("@count", sourceCount);
				metaCmd.Parameters.AddWithValue("@at", DateTime.UtcNow.ToString("O"));
				metaCmd.ExecuteNonQuery();

				transaction.Commit();
				_tableCompleteCache.TryRemove(tableName, out _);
			}
			catch
			{
				transaction.Rollback();
				throw;
			}
		}
	}

	internal IElement? GetRecord(string tableName, Ref key, IElementDefinition? definition, IRecordResolver? resolver)
	{
		lock (_lock)
		{
			using var cmd = _connection!.CreateCommand();
			cmd.CommandText = "SELECT data FROM table_data WHERE name = @table AND id = @id AND variant = @variant";
			cmd.Parameters.AddWithValue("@table", tableName);
			cmd.Parameters.AddWithValue("@id", key.Id);
			cmd.Parameters.AddWithValue("@variant", key.Variant);

			if (cmd.ExecuteScalar() is not string json) return null;

			var attrs = JsonConvert.DeserializeObject<AttributeCollection>(json);
			if (attrs != null && definition != null && resolver != null)
			{
				attrs.SetFallbackContext(definition, resolver);
			}
			return attrs;
		}
	}

	internal IElement? GetRecord(string tableName, string alias, IElementDefinition? definition, IRecordResolver? resolver)
	{
		if (string.IsNullOrEmpty(alias)) return null;

		var fullAlias = $"{tableName}:{alias}";

		lock (_lock)
		{
			using var cmd = _connection!.CreateCommand();
			cmd.CommandText = "SELECT data FROM table_data WHERE alias = @alias LIMIT 1";
			cmd.Parameters.AddWithValue("@alias", fullAlias);

			if (cmd.ExecuteScalar() is not string json) return null;

			var attrs = JsonConvert.DeserializeObject<AttributeCollection>(json);
			if (attrs != null && definition != null && resolver != null)
			{
				attrs.SetFallbackContext(definition, resolver);
			}
			return attrs;
		}
	}

	internal List<IElement> GetAllRecords(string tableName, IElementDefinition? definition, IRecordResolver? resolver)
	{
		lock (_lock)
		{
			var results = new List<IElement>();

			using var cmd = _connection!.CreateCommand();
			cmd.CommandText = "SELECT data FROM table_data WHERE name = @table ORDER BY id";
			cmd.Parameters.AddWithValue("@table", tableName);

			using var reader = cmd.ExecuteReader();
			while (reader.Read())
			{
				var json = reader.GetString(0);
				var attrs = JsonConvert.DeserializeObject<AttributeCollection>(json);
				if (attrs != null)
				{
					if (definition != null && resolver != null)
						attrs.SetFallbackContext(definition, resolver);
					results.Add(attrs);
				}
			}

			return results;
		}
	}

	private void WriteRecord(string tableName, Ref key, string? alias, string json, SqliteTransaction transaction)
	{
		using var cmd = _connection!.CreateCommand();
		cmd.Transaction = transaction;
		cmd.CommandText = @"
            INSERT OR REPLACE INTO table_data (name, id, variant, alias, data)
            VALUES (@table, @id, @variant, @alias, @json)";
		cmd.Parameters.AddWithValue("@table", tableName);
		cmd.Parameters.AddWithValue("@id", key.Id);
		cmd.Parameters.AddWithValue("@variant", key.Variant);
		cmd.Parameters.AddWithValue("@alias", string.IsNullOrEmpty(alias) ? DBNull.Value : $"{tableName}:{alias}");
		cmd.Parameters.AddWithValue("@json", json);
		cmd.ExecuteNonQuery();
	}

	public T? GetApiResponse<T>(string key, TimeSpan? expiration = null)
	{
		lock (_lock)
		{
			using var cmd = _connection!.CreateCommand();
			cmd.CommandText = "SELECT data, created_at FROM api_cache WHERE key = @key";
			cmd.Parameters.AddWithValue("@key", key);

			using var reader = cmd.ExecuteReader();
			if (!reader.Read()) return default;

			if (expiration.HasValue)
			{
				var createdAt = DateTime.Parse(reader.GetString(1), null, DateTimeStyles.RoundtripKind);
				if (DateTime.UtcNow - createdAt > expiration.Value) return default;
			}

			var json = reader.GetString(0);
			return JsonConvert.DeserializeObject<T>(json, WebContractResolver.JsonSettings);
		}
	}

	public void SetApiResponse(string key, object data)
	{
		lock (_lock)
		{
			var json = JsonConvert.SerializeObject(data, WebContractResolver.JsonSettings);
			using var cmd = _connection!.CreateCommand();
			cmd.CommandText = @"
                INSERT OR REPLACE INTO api_cache (key, data, created_at)
                VALUES (@key, @data, @at)";
			cmd.Parameters.AddWithValue("@key", key);
			cmd.Parameters.AddWithValue("@data", json);
			cmd.Parameters.AddWithValue("@at", DateTime.UtcNow.ToString("O"));
			cmd.ExecuteNonQuery();
		}
	}

	public void Dispose()
	{
		_connection?.Close();
		_connection?.Dispose();
		_connection = null;
	}
}
