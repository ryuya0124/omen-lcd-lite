using System.ComponentModel;
using Microsoft.UI.Xaml.Media;

namespace OmenLcdLite.Settings;

public sealed record NamedItem(string Id, string Name);
public sealed record FontItem(string Id, string Name, string Kind, string? Path);

public sealed class TemplateItem : INotifyPropertyChanged
{
    private ImageSource? preview;

    public string Id { get; set; } = "";
    public string Name { get; set; } = "";
    public string Description { get; set; } = "";
    public string Category { get; set; } = "";
    public bool Animated { get; set; }

    /// <summary>Draws on the picture of the user.</summary>
    public bool Photo { get; set; }

    /// <summary>Names of the colors, when the template brings its own.</summary>
    public List<string>? Variants { get; set; }

    public string Kind => Animated ? "動く" : "";

    [System.Text.Json.Serialization.JsonIgnore]
    public ImageSource? Preview
    {
        get => preview;
        set
        {
            preview = value;
            PropertyChanged?.Invoke(this, new PropertyChangedEventArgs(nameof(Preview)));
        }
    }

    public event PropertyChangedEventHandler? PropertyChanged;
}
