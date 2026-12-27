using System.Text.Json.Nodes;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Media.Imaging;
using Windows.Graphics;
using Windows.Storage.Pickers;

namespace OmenLcdLite.Settings;

public sealed partial class MainWindow : Window
{
    private sealed record Choice(string Label, string Key, JsonNode Value)
    {
        public override string ToString() => Label;
    }

    private readonly Engine engine = new();
    private readonly DispatcherTimer timer = new() { Interval = TimeSpan.FromSeconds(2) };
    private JsonObject config = Engine.LoadConfig();
    private string background = "";

    public MainWindow()
    {
        InitializeComponent();
        var scale = GetDpiForWindow(WinRT.Interop.WindowNative.GetWindowHandle(this)) / 96.0;
        AppWindow.Resize(new SizeInt32((int)(1120 * scale), (int)(760 * scale)));

        RateBox.ItemsSource = new List<Choice>
        {
            new("10秒ごと（最軽量）", "interval", "10s"), new("5秒ごと", "interval", "5s"), new("1秒ごと", "interval", "1s"),
            new("5回/秒", "fps", 5), new("10回/秒", "fps", 10), new("15回/秒", "fps", 15), new("24回/秒", "fps", 24),
            new("30回/秒", "fps", 30), new("45回/秒", "fps", 45), new("60回/秒", "fps", 60),
        };
        StepBox.ItemsSource = new List<Choice>
        {
            new("1%", "load-step", 1), new("2%", "load-step", 2), new("5%（軽量）", "load-step", 5), new("10%", "load-step", 10),
        };
        HelperBox.ItemsSource = new List<Choice>
        {
            new("終わるまで待つ", "on-helper", "wait"), new("純正を一時停止して表示する", "on-helper", "suspend"), new("このツールを終了する", "on-helper", "exit"),
        };
        ShowConfig();
        timer.Tick += (_, _) => ShowState();
        timer.Start();
        Closed += (_, _) => timer.Stop();
        ShowState();
        Root.Loaded += async (_, _) => await LoadTemplatesAsync();
    }

    [System.Runtime.InteropServices.DllImport("user32.dll")]
    private static extern uint GetDpiForWindow(nint window);

    private void ShowConfig()
    {
        background = config["background"]?.ToString() ?? "";
        BackgroundText.Text = background == "" ? "なし" : Path.GetFileName(background);
        var fps = config["fps"]?.ToString();
        Select(RateBox, fps is null or "0" ? "interval" : "fps", "10s");
        Select(StepBox, "load-step", "5");
        Select(HelperBox, "on-helper", "wait");
    }

    private void Select(ComboBox box, string key, string fallback)
    {
        var items = (List<Choice>)box.ItemsSource;
        var value = config[key]?.ToString() ?? fallback;
        var index = items.FindIndex(c => c.Key == key && c.Value.ToString() == value);
        if (index < 0)
        {
            // Keep a value that was written by hand.
            items.Add(new Choice($"{value}（設定ファイルの値）", key, config[key]!.DeepClone()));
            box.ItemsSource = null;
            box.ItemsSource = items;
            index = items.Count - 1;
        }
        box.SelectedIndex = index;
    }

    private async Task LoadTemplatesAsync()
    {
        try
        {
            var items = await engine.TemplatesAsync();
            TemplateList.ItemsSource = items;
            var current = config["template"]?.ToString() ?? "dual";
            TemplateList.SelectedItem = items.Find(t => t.Id == current);
            await LoadPreviewsAsync();
        }
        catch (Exception e)
        {
            Show(InfoBarSeverity.Error, "テンプレートを読み込めません。" + e.Message);
        }
    }

    private async Task LoadPreviewsAsync()
    {
        var previews = await engine.PreviewsAsync(background);
        foreach (var item in (List<TemplateItem>)TemplateList.ItemsSource)
        {
            if (!previews.TryGetValue(item.Id, out var data)) continue;
            var image = new BitmapImage { DecodePixelWidth = 312 };
            using var stream = new MemoryStream(data);
            await image.SetSourceAsync(stream.AsRandomAccessStream());
            item.Preview = image;
        }
    }

    private async void PickBackground(object sender, RoutedEventArgs e)
    {
        var picker = new FileOpenPicker();
        WinRT.Interop.InitializeWithWindow.Initialize(picker, WinRT.Interop.WindowNative.GetWindowHandle(this));
        foreach (var type in new[] { ".jpg", ".jpeg", ".png" }) picker.FileTypeFilter.Add(type);
        if (await picker.PickSingleFileAsync() is { } file) await SetBackgroundAsync(file.Path);
    }

    private async void ClearBackground(object sender, RoutedEventArgs e) => await SetBackgroundAsync("");

    private async Task SetBackgroundAsync(string path)
    {
        var previous = background;
        background = path;
        try
        {
            await LoadPreviewsAsync();
        }
        catch (Exception e)
        {
            background = previous;
            Show(InfoBarSeverity.Error, "この画像は使えません。" + e.Message);
        }
        BackgroundText.Text = background == "" ? "なし" : Path.GetFileName(background);
    }

    private async void Apply(object sender, RoutedEventArgs e)
    {
        try
        {
            config = Engine.LoadConfig();
            if (TemplateList.SelectedItem is TemplateItem t) config["template"] = t.Id;
            config["background"] = background;
            config["fps"] = 0;
            foreach (var box in new[] { RateBox, StepBox, HelperBox })
            {
                if (box.SelectedItem is Choice c) config[c.Key] = c.Value.DeepClone();
            }
            Engine.SaveConfig(config);
            if (!Engine.IsRunning())
            {
                Show(InfoBarSeverity.Success, "保存しました。「開始」で表示します。");
                return;
            }
            var (code, output) = await engine.RunAsync("reload");
            if (code == 0) Show(InfoBarSeverity.Success, "保存して反映しました。");
            else Show(InfoBarSeverity.Warning, "保存しましたが、反映できません。" + output);
        }
        catch (Exception error)
        {
            Show(InfoBarSeverity.Error, "保存できません。" + error.Message);
        }
    }

    private async void TogglePower(object sender, RoutedEventArgs e)
    {
        PowerButton.IsEnabled = false;
        try
        {
            var error = Engine.IsRunning() ? (await engine.RunAsync("stop")).Output : await engine.StartAsync();
            if (error != "") Show(InfoBarSeverity.Error, error);
            await Task.Delay(1000);
        }
        catch (Exception error)
        {
            Show(InfoBarSeverity.Error, error.Message);
        }
        PowerButton.IsEnabled = true;
        ShowState();
    }

    private void ShowState()
    {
        var running = Engine.IsRunning();
        var status = Engine.Status();
        PowerButton.Content = running ? "停止" : "開始";
        StateText.Text = running
            ? status.Contains(" WAIT ") ? "待機中：純正の表示が動いています" : "表示中"
            : status.Contains(" STOP ") && !status.Contains("stop requested") ? "停止中：" + Reason(status) : "停止中";
    }

    private static string Reason(string status)
    {
        var text = status[(status.IndexOf(" STOP ", StringComparison.Ordinal) + 6)..];
        return text.Split(';')[0];
    }

    private void Show(InfoBarSeverity severity, string text)
    {
        Message.Severity = severity;
        Message.Message = text;
        Message.IsOpen = true;
    }
}
