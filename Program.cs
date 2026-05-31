using BnsDataWeb.Services;
using Microsoft.Extensions.FileProviders;
using Newtonsoft.Json;

namespace BnsDataWeb;

public class Program
{
	public static void Main(string[] args)
	{
		var builder = WebApplication.CreateBuilder(args);
		builder.Services
			.AddSingleton<GameDataService>()
			.AddOutputCache(options =>
			{
				options.MaximumBodySize = 256 * 1024 * 1024;
				options.SizeLimit = 1 * 1024 * 1024 * 1024;
				options.DefaultExpirationTimeSpan = TimeSpan.FromHours(1);
			})
			.AddControllersWithViews()
			.AddNewtonsoftJson(options =>
			{
				options.SerializerSettings.NullValueHandling = NullValueHandling.Ignore;
				options.SerializerSettings.DefaultValueHandling = DefaultValueHandling.Ignore;
				options.SerializerSettings.ReferenceLoopHandling = ReferenceLoopHandling.Ignore;
				options.SerializerSettings.ContractResolver = new WebContractResolver();
			});

		var app = builder.Build();
		if (!app.Environment.IsDevelopment())
		{
			app.UseExceptionHandler("/Home/Error");
			app.UseHsts();
		}

		app.UseRouting();
		app.UseOutputCache();
		app.MapControllerRoute(
			name: "default",
			pattern: "{controller=Home}/{action=Index}/{id?}");

		app.UseStaticFiles(new StaticFileOptions
		{
			FileProvider = new EmbeddedFileProvider(typeof(Program).Assembly, "BnsDataWeb.Views.static"),
			RequestPath = "/static"
		});

		var gameData = app.Services.GetRequiredService<GameDataService>();
		var config = builder.Configuration;

		var definitionPath = config["GameData:DefinitionPath"];
		var dataPath = config["GameData:Path"];
		var cachePath = config["GameData:CachePath"];

		try
		{
			if (string.IsNullOrEmpty(dataPath) || string.IsNullOrEmpty(definitionPath))
			{
				throw new Exception("未配置游戏数据路径，请在 appsettings.json 中设置 GameData:Path 和 GameData:DefinitionPath");
			}

			gameData.Initialize(dataPath, definitionPath, cachePath);
			app.Logger.LogInformation("游戏数据加载完成: {Path}", dataPath);
		}
		catch (Exception ex)
		{
			app.Logger.LogCritical(ex, "游戏数据加载失败");
			return;
		}

		app.Run();
	}
}