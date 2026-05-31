using Microsoft.AspNetCore.Mvc;

namespace BnsDataWeb.Controllers;

public class HomeController : Controller
{
    public IActionResult Index() => Redirect("/item");
}
