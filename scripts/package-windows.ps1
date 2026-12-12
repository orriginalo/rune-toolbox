param(
 [string]$BinaryPath = 'bin/release/rune-toolbox.exe',
 [string]$OutputDir = 'bin/release',
 [string]$NsisPath = ''
)
$ErrorActionPreference='Stop'
$repoRoot=[IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$binary=[IO.Path]::GetFullPath((Join-Path $repoRoot $BinaryPath))
$output=[IO.Path]::GetFullPath((Join-Path $repoRoot $OutputDir))
if(-not(Test-Path -LiteralPath $binary)){throw 'Build rune-toolbox.exe first'}
$version=(Get-Content (Join-Path $repoRoot 'frontend/package.json') -Raw|ConvertFrom-Json).version
$tool=Get-Command makensis -ErrorAction SilentlyContinue
$nsis=if($NsisPath){$NsisPath}elseif($tool){$tool.Source}else{Join-Path ${env:ProgramFiles(x86)} 'NSIS/makensis.exe'}
if(-not(Test-Path -LiteralPath $nsis)){throw 'Install NSIS 3 (makensis) before packaging'}
New-Item -ItemType Directory -Force -Path $output|Out-Null
$installer=Join-Path $output "RuneToolbox-$version-windows-amd64-installer.exe"
Push-Location $repoRoot
try {
 & wails3 generate webview2bootstrapper -dir build/windows/nsis
 if($LASTEXITCODE -ne 0){throw 'WebView2 bootstrapper generation failed'}
 Push-Location (Join-Path $repoRoot 'build/windows/nsis')
 try { & $nsis '-INPUTCHARSET' 'UTF8' "-DARG_WAILS_AMD64_BINARY=$binary" "-DOUTPUT_FILE=$installer" project.nsi; if($LASTEXITCODE -ne 0){throw 'NSIS compilation failed'} }
 finally{Pop-Location}
}finally{Pop-Location}
Write-Output $installer
