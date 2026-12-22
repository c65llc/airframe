// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
using System;
using System.Collections.Generic;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Text.Json;
using System.Xml.Linq;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Markup;
using Microsoft.UI.Xaml.Media;
using Microsoft.UI.Xaml.Media.Animation;

namespace Notes;

public partial class App : Application
{
    public App()
    {
        Progress("constructor");
        InitializeComponent();
        Progress("initialized");
    }

    private static void Progress(string stage)
    {
        var report = Environment.GetEnvironmentVariable("AIRFRAME_WINUI_REPORT");
        if (report != null) File.AppendAllText(report + ".progress", stage + Environment.NewLine);
    }

    protected override void OnLaunched(LaunchActivatedEventArgs args)
    {
        Progress("launched");
        var checks = new List<string>();
        var failures = new List<string>();
        try
        {
            // App.xaml and Design.cs are extracted verbatim from the guide.
            if (Design.DurationFast.TotalMilliseconds != 150 || Design.WeightStrong.Weight != 650)
                throw new Exception("The guide's duration/weight helpers returned incorrect values.");
            var first = new SplineDoubleKeyFrame { KeySpline = Design.EaseStandard };
            var second = new SplineDoubleKeyFrame { KeySpline = Design.EaseStandard };
            if (ReferenceEquals(first.KeySpline, second.KeySpline) || Math.Abs(first.KeySpline.ControlPoint1.X - 0.2) > 0.000001)
                throw new Exception("The guide's spline helper must return a fresh spline with the token's control points.");
            checks.Add("guide C# helpers and compiled App.xaml");
            var dictionaries = Directory.GetFiles(Path.Combine(AppContext.BaseDirectory, "Dictionaries"), "*.xml").Order().ToArray();
            if (dictionaries.Length != 3) throw new Exception("Expected all three golden dictionaries.");
            var verified = new Dictionary<string, int>();
            foreach (var file in dictionaries)
            {
                Progress("dictionary " + Path.GetFileName(file));
                try { CheckDictionary(file, checks, verified); }
                catch (Exception ex) { failures.Add(Path.GetFileName(file) + ": " + ex); }
            }
            // The goldens carry every resource type the emitter writes; a
            // type that never loaded here was never verified in WinUI.
            foreach (var type in new[] { "Double", "FontFamily", "Thickness", "CornerRadius", "SolidColorBrush", "KeySpline" })
                if (!verified.ContainsKey(type)) failures.Add("No " + type + " resource was verified in any golden dictionary.");
            foreach (var file in Directory.GetFiles(Path.Combine(AppContext.BaseDirectory, "Snippets"), "*.xml").Order())
            {
                Progress("guide snippet " + Path.GetFileName(file));
                try
                {
                    _ = XamlReader.Load(File.ReadAllText(file));
                    checks.Add("guide markup " + Path.GetFileName(file));
                }
                catch (Exception ex) { failures.Add(Path.GetFileName(file) + ": " + ex); }
            }
        }
        catch (Exception ex) { failures.Add(ex.ToString()); }
        var report = Environment.GetEnvironmentVariable("AIRFRAME_WINUI_REPORT")
            ?? Path.Combine(AppContext.BaseDirectory, "result.json");
        Progress("report-started");
        File.WriteAllText(report, JsonSerializer.Serialize(new { windows = Environment.OSVersion.VersionString, dotnet = Environment.Version.ToString(), checks, failures }, new JsonSerializerOptions { WriteIndented = true }));
        Progress("report-written");
        // This disposable host creates no window. End the process explicitly
        // after the synchronous report write, independently of XAML shutdown.
        Environment.Exit(failures.Count == 0 ? 0 : 1);
    }

    private void CheckDictionary(string file, List<string> checks, Dictionary<string, int> verified)
    {
        var text = File.ReadAllText(file);
        // Merge every compiled golden, and also exercise WinUI's loose parser.
        var name = Path.GetFileNameWithoutExtension(file) + ".xaml";
        var original = new ResourceDictionary { Source = new Uri("ms-appx:///Dictionaries/" + name) };
        _ = (ResourceDictionary)XamlReader.Load(text);
        Resources.MergedDictionaries.Add(original);
        var xml = XDocument.Parse(text);
        XNamespace x = "http://schemas.microsoft.com/winfx/2006/xaml";
        var root = xml.Root!;
        var themes = root.Elements().Single(e => e.Name.LocalName == "ResourceDictionary.ThemeDictionaries");
        foreach (var theme in themes.Elements())
        {
            // Select each theme explicitly without changing the machine's contrast
            // settings. Its system ThemeResource colours still resolve in WinUI.
            var selected = new XElement(root.Name, root.Attributes(),
                root.Elements().Where(e => e != themes), theme.Elements());
            var dictionary = (ResourceDictionary)XamlReader.Load(selected.ToString());
            Resources.MergedDictionaries.Add(dictionary);
            try
            {
                foreach (var element in selected.Elements())
                {
                    var key = (string)element.Attribute(x + "Key")!;
                    var value = dictionary[key];
                    switch (element.Name.LocalName)
                    {
                        case "Double":
                            if (Math.Abs((double)value - double.Parse(element.Value, CultureInfo.InvariantCulture)) > 0.000001) throw new Exception("Incorrect numeric resource: " + key);
                            break;
                        case "FontFamily": _ = (FontFamily)value; break;
                        case "Thickness":
                            var thickness = new Thickness(double.Parse(element.Value, CultureInfo.InvariantCulture));
                            if (!thickness.Equals((Thickness)value)) throw new Exception("Incorrect Thickness: " + key);
                            new Border().Padding = (Thickness)value;
                            break;
                        case "CornerRadius":
                            var radius = new CornerRadius(double.Parse(element.Value, CultureInfo.InvariantCulture));
                            if (!radius.Equals((CornerRadius)value)) throw new Exception("Incorrect CornerRadius: " + key);
                            new Border().CornerRadius = (CornerRadius)value;
                            break;
                        case "SolidColorBrush":
                            var color = ((SolidColorBrush)value).Color;
                            var literal = (string)element.Attribute("Color")!;
                            if (literal.StartsWith("{ThemeResource "))
                            {
                                var system = literal.Substring(15, literal.Length - 16);
                                if (!color.Equals(Resources[system])) throw new Exception("Incorrect system colour: " + key);
                            }
                            else
                            {
                                var actual = $"#{color.A:X2}{color.R:X2}{color.G:X2}{color.B:X2}";
                                if (actual != literal) throw new Exception("Incorrect brush colour: " + key);
                            }
                            break;
                        case "KeySpline":
                            var source = (KeySpline)value;
                            // A KeySpline held by a dictionary already has a
                            // parent. Copy its points, as the guide prescribes.
                            var frame = new SplineDoubleKeyFrame { KeySpline = new KeySpline { ControlPoint1 = source.ControlPoint1, ControlPoint2 = source.ControlPoint2 }, Value = 1, KeyTime = TimeSpan.FromMilliseconds(150) };
                            foreach (var (attribute, point) in new[] { ("ControlPoint1", frame.KeySpline.ControlPoint1), ("ControlPoint2", frame.KeySpline.ControlPoint2) })
                            {
                                var xy = ((string)element.Attribute(attribute)!).Split(',').Select(v => double.Parse(v, CultureInfo.InvariantCulture)).ToArray();
                                if (Math.Abs(point.X - xy[0]) > 0.000001 || Math.Abs(point.Y - xy[1]) > 0.000001) throw new Exception("Incorrect KeySpline " + attribute + ": " + key);
                            }
                            break;
                        default: throw new Exception("Unverified resource type: " + element.Name);
                    }
                    verified[element.Name.LocalName] = verified.GetValueOrDefault(element.Name.LocalName) + 1;
                }
                var types = selected.Elements().GroupBy(e => e.Name.LocalName).OrderBy(g => g.Key, StringComparer.Ordinal).Select(g => g.Key + " " + g.Count());
                checks.Add(name + ": " + theme.Attribute(x + "Key")!.Value + " (" + selected.Elements().Count() + " keys: " + string.Join(", ", types) + ")");
            }
            finally { Resources.MergedDictionaries.Remove(dictionary); }
        }
        Resources.MergedDictionaries.Remove(original);
    }
}
