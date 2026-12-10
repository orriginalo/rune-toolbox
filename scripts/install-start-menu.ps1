param(
    [switch]$Build,
    [string]$ExecutablePath = (Join-Path $PSScriptRoot '../../rune-toolbox.exe')
)

$ErrorActionPreference = 'Stop'
$repoRoot = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$executable = [IO.Path]::GetFullPath($ExecutablePath)

if ($Build) {
    Push-Location $repoRoot
    try {
        & wails3 build BIN_DIR=bin/release
        if ($LASTEXITCODE -ne 0) { throw 'Rune Toolbox production build failed.' }
        $built = Join-Path $repoRoot 'bin/release/rune-toolbox.exe'
        if ($built -ne $executable) {
            Copy-Item -LiteralPath $built -Destination $executable -Force
        }
    } finally {
        Pop-Location
    }
}

if (-not (Test-Path -LiteralPath $executable -PathType Leaf)) {
    throw "Executable not found: $executable. Run with -Build to create a production build."
}

$programs = [Environment]::GetFolderPath('Programs')
if ([string]::IsNullOrWhiteSpace($programs)) { throw 'Current-user Start Menu folder is unavailable.' }
[IO.Directory]::CreateDirectory($programs) | Out-Null
$shortcutPath = Join-Path $programs 'Rune Toolbox.lnk'
$shell = New-Object -ComObject WScript.Shell
$shortcut = $shell.CreateShortcut($shortcutPath)
$shortcut.TargetPath = $executable
$shortcut.WorkingDirectory = Split-Path -Parent $executable
$shortcut.IconLocation = "$executable,0"
$shortcut.Description = 'Rune Toolbox'
$shortcut.Save()

$installed = $shell.CreateShortcut($shortcutPath)
if ($installed.TargetPath -ne $executable -or $installed.WorkingDirectory -ne (Split-Path -Parent $executable)) {
    throw 'Start Menu shortcut verification failed.'
}
Write-Output "Installed: $shortcutPath"
Write-Output "Target: $($installed.TargetPath)"
