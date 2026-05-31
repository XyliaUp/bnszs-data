using Newtonsoft.Json;
using Newtonsoft.Json.Serialization;
using Xylia.Preview.Data.Common.Abstractions;

namespace BnsDataWeb.Services;

public class WebContractResolver : DefaultContractResolver
{
	protected override JsonContract CreateContract(Type objectType)
	{
		var contract = base.CreateContract(objectType);

		if (typeof(IElement).IsAssignableFrom(objectType))
		{
			contract.Converter = new WebElementJsonConverter();
		}

		return contract;
	}

	public static JsonSerializerSettings JsonSettings { get; } = new JsonSerializerSettings
	{
		NullValueHandling = NullValueHandling.Ignore,
		DefaultValueHandling = DefaultValueHandling.Ignore,
		ReferenceLoopHandling = ReferenceLoopHandling.Ignore,
		ContractResolver = new WebContractResolver(),
	};
}

internal class WebElementJsonConverter : JsonConverter<IElement>
{
	private const int MaxDepth = 2;

	private static readonly HashSet<string> LeafTypes = ["text", "item", "effect"];

	public override void WriteJson(JsonWriter writer, IElement? element, JsonSerializer serializer) =>
		WriteElement(writer, element, serializer, 0);

	private static void WriteElement(JsonWriter writer, IElement? element, JsonSerializer serializer, int depth)
	{
		if (element is null)
		{
			writer.WriteNull();
			return;
		}

		#region Record Type
		var name = element.OwnerName;
		if (name == "text")
		{
			writer.WriteValue(element.Get<string>("text"));
			return;
		}
		else if (name == "item" && depth > 0)
		{
			writer.WriteStartObject();
			writer.WritePropertyName("id");
			writer.WriteValue(element.Get<int>("id"));
			writer.WritePropertyName("name");
			writer.WriteValue(element.GetName());
			writer.WritePropertyName("grade");
			writer.WriteValue(element.Get<sbyte>("item-grade"));
			writer.WriteEndObject();
			return;
		}
		else if (depth > MaxDepth || (depth > 0 && LeafTypes.Contains(name)))
		{
			writer.WriteValue(element.GetName());
			return;
		}
		#endregion

		#region Attributes
		writer.WriteStartObject();

		foreach (var attribute in element.Attributes)
		{
			if (attribute.Name == "auto-id") continue;

			var val = attribute.ToString();
			if (string.Equals(val, attribute.Definition?.Default, StringComparison.OrdinalIgnoreCase))
				continue;

			writer.WritePropertyName(attribute.Name);

			if (attribute.RawValue is IElement raw)
				WriteElement(writer, raw, serializer, depth + 1);
			else
				serializer.Serialize(writer, attribute);
		}

		writer.WriteEndObject();
		#endregion
	}

	public override IElement ReadJson(JsonReader reader, Type objectType, IElement? existingValue, bool hasExistingValue, JsonSerializer serializer)
	{
		throw new NotImplementedException();
	}
}
