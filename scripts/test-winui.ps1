# SPDX-License-Identifier: AGPL-3.0-only
# Copyright 2026 C65 LLC
$ErrorActionPreference = 'Stop'
$repo = Split-Path $PSScriptRoot -Parent
$stage = Join-Path $repo 'bin/winui-host'
New-Item -ItemType Directory -Force -Path $stage | Out-Null
Get-ChildItem -LiteralPath $stage -Filter 'Guide*.xaml' -File | Remove-Item -Force
Copy-Item -Path "$repo/testdata/winui-host/*" -Destination $stage -Force
$guide = [IO.File]::ReadAllText("$repo/docs/guides/windows.md")
$xmlBlocks = [regex]::Matches($guide, '(?s)```xml\r?\n(.*?)```')
$csBlocks = [regex]::Matches($guide, '(?s)```csharp\r?\n(.*?)```')
if ($xmlBlocks.Count -lt 2 -or $csBlocks.Count -ne 1) { throw 'Expected an App.xaml, XML examples, and one C# helper block in the Windows guide.' }
[IO.File]::WriteAllText("$stage/App.xaml", $xmlBlocks[0].Groups[1].Value)
[IO.File]::WriteAllText("$stage/Design.cs", $csBlocks[0].Groups[1].Value)
New-Item -ItemType Directory -Force -Path "$stage/Dictionaries", "$stage/Snippets" | Out-Null
Get-ChildItem -LiteralPath "$stage/Snippets" -Filter '*.xml' -File | Remove-Item -Force
$goldens = @{
    notes = 'testdata/windows/windows/notes/DesignTokens.xaml'
    tasks = 'testdata/windows/windows/tasks/DesignTokens.xaml'
    default = 'testdata/xaml-default/windows/DesignTokens.xaml'
}
foreach ($name in $goldens.Keys) {
    Copy-Item -LiteralPath (Join-Path $repo $goldens[$name]) -Destination "$stage/Dictionaries/$name.xaml" -Force
    Copy-Item -LiteralPath (Join-Path $repo $goldens[$name]) -Destination "$stage/Dictionaries/$name.xml" -Force
}
Copy-Item -LiteralPath "$stage/Dictionaries/notes.xaml" -Destination "$stage/DesignTokens.xaml" -Force
for ($i = 1; $i -lt $xmlBlocks.Count; $i++) {
    # Keep raw snippets for XamlReader, and compile the same markup as XAML Pages.
    [IO.File]::WriteAllText("$stage/Snippets/Guide$i.xml", $xmlBlocks[$i].Groups[1].Value)
    [IO.File]::WriteAllText("$stage/Guide$i.xaml", $xmlBlocks[$i].Groups[1].Value)
}
$csproj = "$stage/WinUIHost.csproj"
dotnet build $csproj -p:Platform=x64 --nologo
if ($LASTEXITCODE -ne 0) { throw 'WinUI compilation failed.' }
$output = "$stage/bin/x64/Debug/net8.0-windows10.0.19041.0/win-x64"
Copy-Item -LiteralPath "$stage/Snippets" -Destination $output -Recurse -Force
$env:AIRFRAME_WINUI_REPORT = "$stage/result.json"
if (Test-Path -LiteralPath $env:AIRFRAME_WINUI_REPORT) { Remove-Item -LiteralPath $env:AIRFRAME_WINUI_REPORT }
$process = Start-Process -FilePath "$output/WinUIHost.exe" -WindowStyle Hidden -PassThru
if (-not $process.WaitForExit(45000)) {
    Stop-Process -Id $process.Id
    throw 'WinUI validation timed out.'
}
if (-not (Test-Path -LiteralPath $env:AIRFRAME_WINUI_REPORT)) { throw "WinUI exited without a report (exit $($process.ExitCode))." }
$result = Get-Content -LiteralPath $env:AIRFRAME_WINUI_REPORT -Raw | ConvertFrom-Json
$result.checks | Write-Output
if ($result.failures.Count -gt 0) { throw ($result.failures -join "`n") }
# One check for the guide's helpers, one per theme dictionary of each golden
# (Light, Dark, and HighContrast or Default), and one per guide snippet.
$themes = 0
foreach ($path in $goldens.Values) {
    $themes += ([xml](Get-Content -LiteralPath (Join-Path $repo $path) -Raw)).DocumentElement.'ResourceDictionary.ThemeDictionaries'.ResourceDictionary.Count
}
$expected = 1 + $themes + $xmlBlocks.Count - 1
if ($result.checks.Count -ne $expected) { throw "WinUI report has $($result.checks.Count) checks, expected $($expected): not every dictionary/theme and guide snippet was covered." }
Write-Output 'WinUI validation passed.'
