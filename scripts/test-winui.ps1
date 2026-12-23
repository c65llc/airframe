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
function Invoke-WinUIValidation([string] $report) {
    $env:AIRFRAME_WINUI_REPORT = $report
    $progress = "$report.progress"
    foreach ($previous in @($report, $progress)) {
        if (Test-Path -LiteralPath $previous) { Remove-Item -LiteralPath $previous }
    }
    $process = Start-Process -FilePath "$output/WinUIHost.exe" -WindowStyle Hidden -PassThru
    if (-not $process.WaitForExit(45000)) {
        # Distinguish validation/startup hangs from a completed report whose
        # windowless process failed to terminate. Both remain failures.
        if (Test-Path -LiteralPath $report) { Get-Content -LiteralPath $report -Raw | Write-Host }
        else { Write-Host 'WinUI has not produced its validation report.' }
        if (Test-Path -LiteralPath $progress) { Get-Content -LiteralPath $progress | Write-Host }
        else { Write-Host 'WinUI has not reached its managed application constructor.' }
        Stop-Process -Id $process.Id
        throw 'WinUI validation timed out.'
    }
    if (Test-Path -LiteralPath $progress) { $progressLines = @(Get-Content -LiteralPath $progress) }
    else { $progressLines = @() }
    $progressLines | Write-Host
    if (-not (Test-Path -LiteralPath $report)) { throw "WinUI exited without a report (exit $($process.ExitCode))." }
    foreach ($expectedStage in @('constructor', 'initialized', 'launched', 'report-written')) {
        if ($progressLines -notcontains $expectedStage) { throw "WinUI did not report the $expectedStage validation stage." }
    }
    $process.Refresh()
    if ($null -eq $process.ExitCode) { throw 'WinUI did not return a process exit code.' }
    return [pscustomobject]@{
        ExitCode = $process.ExitCode
        Report = (Get-Content -LiteralPath $report -Raw | ConvertFrom-Json)
    }
}
$positive = Invoke-WinUIValidation "$stage/result.json"
$result = $positive.Report
if ($positive.ExitCode -ne 0) { throw "WinUI validation failed with exit $($positive.ExitCode): $($result.failures -join '; ')" }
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
# A separate negative case proves the host rejects a real malformed dictionary
# and returns failure to its caller. It does not repeat the positive case.
$dictionary = Join-Path $output 'Dictionaries/notes.xml'
$original = [IO.File]::ReadAllBytes($dictionary)
$text = [Text.Encoding]::UTF8.GetString($original)
$number = [regex]::new('(<x:Double\b[^>]*>)[^<]+(</x:Double>)')
$invalid = $number.Replace($text, '${1}not-a-number${2}', 1)
if ($invalid -eq $text) { throw 'The negative WinUI case found no numeric resource to corrupt.' }
try {
    [IO.File]::WriteAllText($dictionary, $invalid)
    $negative = Invoke-WinUIValidation "$stage/invalid-result.json"
} finally {
    [IO.File]::WriteAllBytes($dictionary, $original)
}
if ($negative.ExitCode -eq 0 -or $negative.Report.failures.Count -eq 0) { throw 'WinUI accepted an invalid resource dictionary.' }
if (($negative.Report.failures -join "`n") -notmatch 'notes.xml') { throw 'WinUI failed without identifying the corrupted dictionary.' }
Write-Output 'WinUI validation and invalid-dictionary rejection passed.'
