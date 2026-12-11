param(
    [switch]$Build,
    [string]$ExecutablePath = (Join-Path $env:LOCALAPPDATA 'runedeluxe/programs/rune-toolbox/rune-toolbox.exe')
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
        & go run ./cmd/install -exe $built -modules ../modules
        if ($LASTEXITCODE -ne 0) { throw 'Rune deployment failed.' }
        if ($built -ne $executable -and -not (Test-Path -LiteralPath $executable)) {
            throw 'Deployment target does not match ExecutablePath.'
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
