# Windows XAML validation host

Run `./scripts/test-winui.ps1` from the repository root on Windows with
the .NET 8 runtime and a .NET 8 or later SDK. NuGet supplies the pinned
Windows App SDK 1.8 and Windows SDK build tools; no Visual Studio project
or system-wide Windows App Runtime installation is required.

The script stages this host under `bin/winui-host/`, extracts the guide's
App.xaml, C# helpers and every other XML snippet verbatim, and compiles
them with all three golden dictionaries. It runs a self-contained WinUI
host with no visible window, merges each compiled dictionary and checks
every key's type and value under each explicit theme, including system
colour resolution in HighContrast and fallback colours in Default.
`Thickness` and `CornerRadius` resources (dimension tokens whose `xaml`
asks for them) are assigned to a `Border`'s `Padding` and `CornerRadius`,
and the run fails unless every resource type the emitter writes was
verified in at least one golden.
It also parses the raw dictionaries and guide snippets in WinUI and
uses the guide's spline helper in two independent key frames.

The result is written to `bin/winui-host/result.json`. Compilation errors,
runtime errors, missing reports, timeouts and failed checks fail the script.
The Windows CI matrix runs it after the Go tests.

HighContrast dictionaries are selected explicitly without changing system
accessibility settings. This verifies the keys and system-colour mappings;
it does not test a live contrast-theme switch or visual accessibility.

The windowless host explicitly terminates its process only after writing its
complete report. The runner checks its exit code as well as the report and keeps
the 45-second deadline for each invocation. A separate negative case corrupts a
numeric resource in a staged copy, requires a failed report naming that dictionary
and a nonzero exit code, and restores the original bytes in `finally`. The positive
case still requires every dictionary/theme and guide snippet to be covered.
Timeouts print any completed report so startup/validation and shutdown failures
can be distinguished without accepting either as a pass.

Each invocation also records its managed constructor, XAML initialization,
launch, dictionary and snippet stages, and completion of the report in a
separate `.progress` file. The launcher prints these markers on both completed
and timed-out invocations and requires the lifecycle markers on every completed
report. A missing progress file indicates the constructor was not reached.
