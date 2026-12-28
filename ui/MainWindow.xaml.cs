using System.Diagnostics;
using System.Text.Json.Nodes;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Media.Imaging;
using Windows.Graphics;
using Windows.Storage.Pickers;

namespace OmenLcdLite.Settings;

/// <summary>Every change is saved and shown on the LCD right away.</summary>
public sealed partial class MainWindow : Window
{
    private sealed record Choice(string Label, string Key, JsonNode Value)
    {
        public override string ToString() => Label;
    }

    private readonly Engine engine = new();
    private readonly DispatcherTimer stateTimer = new() { Interval = TimeSpan.FromSeconds(2) };
    private readonly DispatcherTimer saveTimer = new() { Interval = TimeSpan.FromMilliseconds(300) };
    private const string AllCategories = "すべて";

    private JsonObject config = [];
    private List<TemplateItem> templates = [];
    private TemplateItem? selected;
    private string background = "";
    private string previewed = "";
    private string previewedVariant = "";
    private int previewRequest;
    private bool loading = true;
    private string? error;

    public MainWindow()
    {
        InitializeComponent();
        var scale = GetDpiForWindow(WinRT.Interop.WindowNative.GetWindowHandle(this)) / 96.0;
        AppWindow.Resize(new SizeInt32((int)(1180 * scale), (int)(800 * scale)));
        AppWindow.SetIcon(Path.Combine(AppContext.BaseDirectory, "app.ico"));
        AppWindow.TitleBar.PreferredTheme = Microsoft.UI.Windowing.TitleBarTheme.UseDefaultAppMode;

        RateBox.ItemsSource = new List<Choice>
        {
            new("10秒ごと（最も軽い）", "interval", "10s"), new("5秒ごと", "interval", "5s"), new("1秒ごと", "interval", "1s"),
            new("毎秒5回", "fps", 5), new("毎秒10回", "fps", 10), new("毎秒15回", "fps", 15), new("毎秒24回", "fps", 24),
            new("毎秒30回（標準）", "fps", 30), new("毎秒45回", "fps", 45), new("毎秒60回", "fps", 60),
        };
        BackdropBox.ItemsSource = new List<Choice> { new("深い色を敷く（標準）", "backdrop", "color"), new("黒のまま", "backdrop", "black") };
        LightBox.ItemsSource = new List<Choice>
        {
            new("100%", "brightness", 100), new("80%（標準）", "brightness", 80), new("60%", "brightness", 60), new("40%", "brightness", 40), new("20%", "brightness", 20),
        };
        FadeBox.ItemsSource = new List<Choice>
        {
            new("すぐに変える", "fade", "0s"), new("速い（0.2秒）", "fade", "200ms"), new("標準（0.4秒）", "fade", "400ms"),
            new("ゆっくり（0.7秒）", "fade", "700ms"), new("とてもゆっくり（1秒）", "fade", "1s"),
        };
        StepBox.ItemsSource = new List<Choice>
        {
            new("1%", "load-step", 1), new("2%", "load-step", 2), new("5%", "load-step", 5), new("10%", "load-step", 10),
        };
        IdleBox.ItemsSource = new List<Choice>
        {
            new("消さない", "idle-off", "0s"), new("1分後", "idle-off", "1m"), new("3分後", "idle-off", "3m"), new("5分後", "idle-off", "5m"),
            new("10分後", "idle-off", "10m"), new("15分後", "idle-off", "15m"), new("30分後", "idle-off", "30m"), new("1時間後", "idle-off", "1h"),
        };
        HelperBox.ItemsSource = new List<Choice>
        {
            new("終わるまで待つ", "on-helper", "wait"), new("純正を一時停止して表示する", "on-helper", "suspend"), new("このツールを終了する", "on-helper", "exit"),
        };
        stateTimer.Tick += (_, _) => ShowState();
        saveTimer.Tick += async (_, _) => { saveTimer.Stop(); await SaveAsync(); };
        Closed += (_, _) =>
        {
            stateTimer.Stop();
            if (!saveTimer.IsEnabled) return;
            saveTimer.Stop();
            _ = SaveAsync(); // the file is written before the first await
        };
        Root.Loaded += async (_, _) => await LoadAsync();
    }

    [System.Runtime.InteropServices.DllImport("user32.dll")]
    private static extern uint GetDpiForWindow(nint window);

    private async Task LoadAsync()
    {
        try
        {
            config = engine.LoadConfig();
            templates = await engine.ListAsync<TemplateItem>("templates");
            selected = templates.Find(t => t.Id == (config["template"]?.ToString() ?? "dual"));
            ColorBox.ItemsSource = (await engine.ListAsync<NamedItem>("colors")).ConvertAll(c => new Choice(c.Name, "colors", c.Id));
            ShowFonts(await engine.ListAsync<FontItem>("fonts"), config["font"]?.ToString() ?? "auto");
            CoreBox.ItemsSource = (await engine.ListAsync<NamedItem>("cores")).ConvertAll(c => new Choice(c.Name, "cpus", c.Id))
                .Prepend(new("自動（音のコアを避ける）", "cpus", "auto")).Append(new("制限しない", "cpus", "all")).ToList();
            background = config["background"]?.ToString() ?? "";
            Select(ColorBox, "colors", "ember");
            ShowVariants(int.TryParse(config["variant"]?.ToString(), out var variant) ? variant : 1);
            // Without fps, a written interval counts; the program does the same.
            var slow = config["fps"] is { } fps ? fps.ToString() == "0" : config["interval"] != null;
            Select(RateBox, slow ? "interval" : "fps", slow ? "10s" : "30");
            Select(BackdropBox, "backdrop", "color");
            Select(LightBox, "brightness", "80");
            Select(FadeBox, "fade", "400ms");
            Select(StepBox, "load-step", "5");
            Select(IdleBox, "idle-off", "5m");
            Select(CoreBox, "cpus", "auto");
            Select(HelperBox, "on-helper", "wait");
            foreach (var name in templates.Select(t => t.Category).Distinct().Prepend(AllCategories))
                CategoryBar.Items.Add(new SelectorBarItem { Text = name });
            CategoryBar.SelectedItem = CategoryBar.Items[0]; // fills the list
            loading = false;
            FontBox.IsEnabled = true;
            ShowDetails();
            ShowState();
            stateTimer.Start();
            await LoadPreviewsAsync();
            AutostartText.Text = await Engine.HasTaskAsync()
                ? "ログオン時に自動で起動します。変更は自動で保存されます。"
                : "自動起動は未設定です。セットアップをもう一度実行すると設定できます。変更は自動で保存されます。";
        }
        catch (Exception e)
        {
            Fail("設定を読み込めません。" + e.Message);
        }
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

    private void CategoryChanged(SelectorBar sender, SelectorBarSelectionChangedEventArgs args)
    {
        var name = sender.SelectedItem?.Text ?? AllCategories;
        var before = loading;
        loading = true; // looking at another category changes no setting
        TemplateList.ItemsSource = templates.FindAll(t => name == AllCategories || t.Category == name);
        TemplateList.SelectedItem = selected;
        loading = before;
        if (TemplateList.SelectedItem != null) TemplateList.ScrollIntoView(selected);
    }

    private void TemplateChanged(object sender, SelectionChangedEventArgs e)
    {
        if (loading || TemplateList.SelectedItem is not TemplateItem t) return;
        selected = t;
        loading = true;
        ShowVariants(1);
        loading = false;
        SettingChanged(sender, e);
    }

    private void ShowVariants(int number)
    {
        var names = selected?.Variants ?? [];
        VariantBox.ItemsSource = names.Select((name, i) => new Choice(name, "variant", i + 1)).ToList();
        VariantBox.SelectedIndex = Math.Min(number, names.Count) - 1;
        VariantBox.Visibility = names.Count > 0 ? Visibility.Visible : Visibility.Collapsed;
        ColorBox.Visibility = names.Count > 0 ? Visibility.Collapsed : Visibility.Visible;
    }

    private static string Value(ComboBox box) => (box.SelectedItem as Choice)?.Value.ToString() ?? "";

    private void ShowDetails()
    {
        BackgroundPanel.Visibility = selected is { Photo: true } ? Visibility.Visible : Visibility.Collapsed;
        RateText.Text = selected is { Animated: true } && RateBox.SelectedItem is Choice { Key: "interval" }
            ? "この表示を動かすには、毎秒5回以上を選んでください。"
            : "回数を上げると滑らかに動き、CPUを少し多く使います。";
        FadeText.Text = RateBox.SelectedItem is Choice { Key: "interval" }
            ? "毎秒5回以上のときだけ滑らかに変わります。"
            : "数字が次の値へ溶け替わる時間です。";
        BackgroundText.Text = background == "" ? "標準のグラデーション" : Path.GetFileName(background);
        ClearButton.IsEnabled = background != "";
        HelperText.Text = Value(HelperBox) switch
        {
            "wait" => "純正が動いている間は何も送りません。再起動すると純正が先に動くため、この表示は出ません。",
            "suspend" => "純正を止めて、この表示を続けます。このツールが終わると純正は元どおり動きます。",
            _ => "純正が動き出したら終了します。",
        };
    }

    private void SettingChanged(object sender, SelectionChangedEventArgs e)
    {
        if (loading) return;
        ShowDetails();
        saveTimer.Stop();
        saveTimer.Start();
    }

    private async Task SaveAsync()
    {
        try
        {
            config = engine.LoadConfig();
            if (selected != null) config["template"] = selected.Id;
            config["background"] = background;
            config["variant"] = 1;
            config["fps"] = 0; // unless the chosen rate says otherwise
            foreach (var box in new[] { ColorBox, FontBox, VariantBox, BackdropBox, LightBox, RateBox, FadeBox, StepBox, CoreBox, IdleBox, HelperBox })
            {
                if (box.SelectedItem is Choice c) config[c.Key] = c.Value.DeepClone();
            }
            Engine.SaveConfig(config);
            error = null;
            if (Engine.IsRunning())
            {
                var (code, output) = await engine.RunAsync("reload");
                if (code != 0) error = "保存しましたが、表示に反映できません。" + output;
            }
            await LoadPreviewsAsync();
        }
        catch (Exception e)
        {
            error = "保存できません。" + e.Message;
        }
        ShowState();
    }

    private async Task LoadPreviewsAsync()
    {
        var request = ++previewRequest;
        var font = Value(FontBox);
        var wanted = Value(ColorBox) + "|" + Value(BackdropBox) + "|" + font + "|" + background;
        var variant = VariantBox.SelectedIndex + 1;
        var current = selected;
        var chosen = variant > 0 && current != null ? current.Id + variant : "";
        if (wanted == previewed && (chosen == "" || chosen == previewedVariant)) return;
        var previews = await engine.PreviewsAsync(background, Value(ColorBox), Value(BackdropBox), current?.Id ?? "dual", Math.Max(variant, 1).ToString(), font);
        if (request != previewRequest) return;
        // 連続で変更した場合、古い処理が新しいプレビューを上書きしないよう一括で反映する。
        var updates = new List<(TemplateItem Item, BitmapImage Image)>();
        foreach (var item in templates)
        {
            if (wanted == previewed && item != current) continue;
            if (!previews.TryGetValue(item.Id, out var data)) continue;
            var image = new BitmapImage { DecodePixelWidth = 312 };
            using var stream = new MemoryStream(data);
            await image.SetSourceAsync(stream.AsRandomAccessStream());
            if (request != previewRequest) return;
            updates.Add((item, image));
        }
        foreach (var (item, image) in updates) item.Preview = image;
        previewed = wanted;
        previewedVariant = chosen;
    }

    private void ShowFonts(List<FontItem> fonts, string id)
    {
        // 同じファミリー名の太字や別バージョンはファイル名で区別する。
        var duplicates = fonts.GroupBy(f => f.Name).Where(g => g.Count() > 1).Select(g => g.Key).ToHashSet();
        var choices = fonts.ConvertAll(f => new Choice(
            duplicates.Contains(f.Name) ? $"{f.Name}  {Path.GetFileName(f.Path)}" : f.Name, "font", f.Id));
        var index = fonts.FindIndex(f => string.Equals(f.Id, id, StringComparison.OrdinalIgnoreCase));
        if (index < 0 && !id.StartsWith("custom:", StringComparison.Ordinal) && Path.HasExtension(id))
        {
            // 設定ファイルに直接書かれたフォントのパスも保持する。
            index = choices.Count;
            choices.Add(new Choice($"{id}（設定ファイルの値）", "font", id));
        }
        var before = loading;
        loading = true;
        FontBox.ItemsSource = choices;
        FontBox.SelectedIndex = Math.Max(0, index);
        loading = before;
    }

    private async void FontChanged(object sender, SelectionChangedEventArgs e)
    {
        if (loading || FontBox.SelectedItem == null) return;
        saveTimer.Stop();
        await SaveAsync();
    }

    private async void PickFont(object sender, RoutedEventArgs e)
    {
        FontBox.IsEnabled = false;
        try
        {
            var picker = new FileOpenPicker();
            WinRT.Interop.InitializeWithWindow.Initialize(picker, WinRT.Interop.WindowNative.GetWindowHandle(this));
            foreach (var type in new[] { ".ttf", ".otf", ".ttc" }) picker.FileTypeFilter.Add(type);
            if (await picker.PickSingleFileAsync() is not { } file) return;
            var (fonts, id) = await engine.AddFontAsync(file.Path);
            ShowFonts(fonts, id);
            await ApplyFontListAsync();
        }
        catch (Exception problem)
        {
            Fail("フォントを追加できません。" + problem.Message);
        }
        finally
        {
            FontBox.IsEnabled = true;
        }
    }

    private void OpenFontsFolder(object sender, RoutedEventArgs e)
    {
        try
        {
            Directory.CreateDirectory(Engine.CustomFontsDir);
            Process.Start(new ProcessStartInfo(Engine.CustomFontsDir) { UseShellExecute = true })?.Dispose();
        }
        catch (Exception problem)
        {
            Fail("フォルダを開けません。" + problem.Message);
        }
    }

    private async void ReloadFonts(object sender, RoutedEventArgs e)
    {
        FontBox.IsEnabled = false;
        try
        {
            ShowFonts(await engine.ListAsync<FontItem>("fonts"), Value(FontBox));
            await ApplyFontListAsync();
        }
        catch (Exception problem)
        {
            Fail("フォントを再読み込みできません。" + problem.Message);
        }
        finally
        {
            FontBox.IsEnabled = true;
        }
    }

    private async Task ApplyFontListAsync()
    {
        // 同名のファイルを入れ替えた場合も本体と全プレビューを更新する。
        previewRequest++;
        previewed = "";
        saveTimer.Stop();
        await SaveAsync();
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
        catch (Exception)
        {
            background = previous;
            Fail("この画像は使えません。8192ピクセル以下のPNGかJPEGを選んでください。");
            return;
        }
        ShowDetails();
        await SaveAsync();
    }

    private void PauseHelper(object sender, RoutedEventArgs e) =>
        HelperBox.SelectedIndex = ((List<Choice>)HelperBox.ItemsSource).FindIndex(c => c.Value.ToString() == "suspend");

    private async void TogglePower(object sender, RoutedEventArgs e)
    {
        PowerButton.IsEnabled = false;
        try
        {
            var running = Engine.IsRunning();
            var output = running ? (await engine.RunAsync("stop")).Output : await engine.StartAsync();
            error = output == "" ? null : output;
            for (var i = 0; i < 20 && Engine.IsRunning() == running; i++) await Task.Delay(200);
        }
        catch (Exception problem)
        {
            error = problem.Message;
        }
        PowerButton.IsEnabled = true;
        ShowState();
    }

    private void ShowState()
    {
        var running = Engine.IsRunning();
        var (kind, detail) = Engine.Status();
        PowerButton.Content = running ? "停止" : "開始";
        PauseHelperButton.Visibility = Visibility.Collapsed;
        if (running) StateText.Text = kind switch { "WAIT" => "待機中", "DARK" => "消灯中（無操作）", "OFFLINE" => "LCDに接続できません", _ => "表示中" };
        else StateText.Text = "停止中";

        if (error != null) Show(InfoBarSeverity.Error, error);
        else if (running && kind == "WAIT")
        {
            Show(InfoBarSeverity.Informational, "純正の表示が動いているため待っています。");
            PauseHelperButton.Visibility = Visibility.Visible;
        }
        else if (running && kind == "OFFLINE") Show(InfoBarSeverity.Warning, "LCDに接続できません。間隔を空けて自動で試します。");
        else if (running && detail.Contains("background error")) Show(InfoBarSeverity.Warning, "背景の画像を読み込めないため、標準の背景で表示しています。");
        else if (running && detail.Contains("config error")) Show(InfoBarSeverity.Warning, "設定ファイルに誤りがあるため、前の設定で表示しています。" + After(detail, "config error:"));
        else if (!running && kind == "STOP" && detail.StartsWith("no supported LCD"))
            Show(InfoBarSeverity.Warning, "このPCには対応するLCDがないため、何もせず終了しました。");
        else if (!running && kind == "STOP" && !detail.StartsWith("stop requested") && !detail.StartsWith("max-time"))
            Show(InfoBarSeverity.Warning, "前回はエラーで止まりました。" + detail.Split(';')[0]);
        else Message.IsOpen = false;
    }

    private static string After(string text, string mark) => text[(text.IndexOf(mark, StringComparison.Ordinal) + mark.Length)..];

    private void Fail(string text)
    {
        error = text;
        ShowState();
        error = null; // shown until the next change of state
        stateTimer.Stop();
        stateTimer.Start();
    }

    private void Show(InfoBarSeverity severity, string text)
    {
        Message.Severity = severity;
        Message.Message = text;
        Message.IsOpen = true;
    }
}
