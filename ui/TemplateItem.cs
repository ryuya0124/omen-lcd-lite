using System.ComponentModel;
using Microsoft.UI.Xaml.Media;

namespace OmenLcdLite.Settings;

public sealed record NamedItem(string Id, string Name);

public sealed class TemplateItem : INotifyPropertyChanged
{
    private ImageSource? preview;

    public string Id { get; set; } = "";
    public string Name { get; set; } = "";
    public string Description { get; set; } = "";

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
