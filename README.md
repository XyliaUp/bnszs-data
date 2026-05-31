BnsDataWeb
==========================
A web-based Blade & Soul game data viewer, similar to [yast.vercel.app](https://yast.vercel.app/), but targets the **Chinese server** of Blade & Soul.

Important Notice
==========================
This repository **cannot be compiled on its own**, as its dependency **Preview.Core** is **not open-sourced** due to concerns that it could be used maliciously.

If you just want to use the tool, you can directly visit [data.bnszs.com](https://data.bnszs.com).

Environment
==========================
.NET 8.0 SDK

Third Party Library
==========================
| Library | License | Use to |
| :----:  | :----:  | :----: |
| [Microsoft.AspNetCore.Mvc.NewtonsoftJson](https://learn.microsoft.com/aspnet/core) | MIT | JSON serialization |
| [Microsoft.Data.Sqlite](https://learn.microsoft.com/dotnet/standard/data/sqlite) | MIT | SQLite database access |
| [HtmlAgilityPack](https://html-agility-pack.net) | MIT | HTML parsing and manipulation |
