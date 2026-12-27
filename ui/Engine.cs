using System.Diagnostics;
using System.Text;
using System.Text.Json;
using System.Text.Json.Nodes;

namespace OmenLcdLite.Settings;

/// <summary>Talks to the Go program: commands, the config file and the status file.</summary>
internal sealed class Engine
{
    private const string TaskName = "OMEN LCD Lite";

    public static string ConfigPath { get; } = Path.Combine(
        Environment.GetFolderPath(Environment.SpecialFolder.ApplicationData), "omen-lcd-lite", "config.json");

    /// <summary>The logon task writes to ProgramData, a manual start to the user's folder.</summary>
    private static readonly string[] StatusPaths =
    [
        Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.CommonApplicationData), "omen-lcd-lite", "status.txt"),
        Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "omen-lcd-lite", "status.txt"),
    ];

    /// <summary>The program next to this one, or in a parent folder of a development build.</summary>
    public string? Program { get; } = Find();

    private static string? Find()
    {
        for (var dir = new DirectoryInfo(AppContext.BaseDirectory); dir != null; dir = dir.Parent)
        {
            var file = Path.Combine(dir.FullName, "omen-lcd-lite.exe");
            if (File.Exists(file)) return file;
        }
        return null;
    }

    public async Task<(int Code, string Output)> RunAsync(params string[] args)
    {
        if (Program == null) return (-1, "omen-lcd-lite.exe が見つかりません。");
        return await ExecuteAsync(Program, args);
    }

    private static async Task<(int, string)> ExecuteAsync(string file, string[] args)
    {
        var info = new ProcessStartInfo(file)
        {
            UseShellExecute = false,
            CreateNoWindow = true,
            RedirectStandardOutput = true,
            StandardOutputEncoding = Encoding.UTF8,
        };
        foreach (var a in args) info.ArgumentList.Add(a);
        using var p = Process.Start(info)!;
        using var limit = new CancellationTokenSource(TimeSpan.FromSeconds(20));
        try
        {
            var output = await p.StandardOutput.ReadToEndAsync(limit.Token);
            await p.WaitForExitAsync(limit.Token);
            return (p.ExitCode, output.Trim());
        }
        catch (OperationCanceledException)
        {
            p.Kill();
            return (-1, "応答がありません。");
        }
    }

    /// <summary>Reads the answer of the "templates" or "colors" command.</summary>
    public async Task<List<T>> ListAsync<T>(string command)
    {
        var (code, output) = await RunAsync(command);
        if (code != 0) throw new InvalidOperationException(output);
        return JsonSerializer.Deserialize<List<T>>(output,
            new JsonSerializerOptions { PropertyNameCaseInsensitive = true }) ?? [];
    }

    /// <summary>Renders every template with sample values and returns the JPEG data by ID.</summary>
    public async Task<Dictionary<string, byte[]>> PreviewsAsync(string background, string colors, string backdrop, string template, string variant)
    {
        var dir = Directory.CreateTempSubdirectory("omen-lcd-lite-").FullName;
        try
        {
            var (code, output) = await RunAsync("render", "--demo", "--out", dir, "--background", background, "--colors", colors, "--backdrop", backdrop,
                "--template", template, "--variant", variant);
            if (code != 0) throw new InvalidOperationException(output);
            return Directory.GetFiles(dir, "*.jpg").ToDictionary(f => Path.GetFileNameWithoutExtension(f)!, File.ReadAllBytes);
        }
        finally
        {
            Directory.Delete(dir, true);
        }
    }

    public static async Task<bool> HasTaskAsync() =>
        (await ExecuteAsync(Path.Combine(Environment.SystemDirectory, "schtasks.exe"), ["/query", "/tn", TaskName])).Item1 == 0;

    /// <summary>Starts the logon task when it is installed, otherwise the program itself.</summary>
    public async Task<string> StartAsync()
    {
        var schtasks = Path.Combine(Environment.SystemDirectory, "schtasks.exe");
        var (code, _) = await ExecuteAsync(schtasks, ["/run", "/tn", TaskName]);
        if (code == 0) return "";
        if (Program == null) return "omen-lcd-lite.exe が見つかりません。";
        Process.Start(new ProcessStartInfo(Program, "run") { UseShellExecute = false })?.Dispose();
        return "";
    }

    /// <summary>The settings of the user on top of the defaults that the installer wrote.</summary>
    public JsonObject LoadConfig()
    {
        var config = Program == null ? [] : Load(Path.Combine(Path.GetDirectoryName(Program)!, "defaults.json"));
        foreach (var (key, value) in Load(ConfigPath)) config[key] = value?.DeepClone();
        return config;
    }

    private static JsonObject Load(string path)
    {
        try
        {
            return JsonNode.Parse(File.ReadAllText(path)) as JsonObject ?? [];
        }
        catch (Exception e) when (e is IOException or JsonException or UnauthorizedAccessException)
        {
            return [];
        }
    }

    public static void SaveConfig(JsonObject config)
    {
        Directory.CreateDirectory(Path.GetDirectoryName(ConfigPath)!);
        var temp = ConfigPath + ".new";
        File.WriteAllText(temp, config.ToJsonString(new JsonSerializerOptions { WriteIndented = true }));
        File.Move(temp, ConfigPath, true);
    }

    public static bool IsRunning()
    {
        if (!Mutex.TryOpenExisting(@"Local\OmenLcdLite", out var m)) return false;
        m.Dispose();
        return true;
    }

    /// <summary>The status file holds "time KIND detail".</summary>
    public static (string Kind, string Detail) Status()
    {
        try
        {
            var newest = StatusPaths.MaxBy(File.GetLastWriteTimeUtc)!;
            using var s = new FileStream(newest, FileMode.Open, FileAccess.Read, FileShare.ReadWrite | FileShare.Delete);
            using var r = new StreamReader(s);
            var parts = r.ReadToEnd().Trim().Split(' ', 3);
            return parts.Length == 3 ? (parts[1], parts[2]) : ("", "");
        }
        catch (Exception e) when (e is IOException or UnauthorizedAccessException)
        {
            return ("", "");
        }
    }
}
