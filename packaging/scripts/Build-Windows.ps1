param(
    [string]$Version = '1.0.0',
    [string]$Arch = 'amd64',
    [ValidateSet('perMachine', 'perUser')]
    [string]$Scope = 'perMachine',
    [string]$OutDir = '',
    [string]$Schema = 'dbo',
    [string]$PipelineTable = 'flow_pipeline_content',
    [string]$OptionsTable = 'flow_options_content',
    [string]$ConfigTable = 'flow_config_content'
)

$ErrorActionPreference = 'Stop'
$scriptDir = $PSScriptRoot
$repoRoot = (Resolve-Path (Join-Path $scriptDir '../..')).Path
$pkgDir = Join-Path $repoRoot 'packaging'
if (-not $OutDir) {
    $OutDir = Join-Path $repoRoot 'dist/windows'
}

$stageDir = Join-Path ([System.IO.Path]::GetTempPath()) ("flow-tools-win-" + [System.Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force -Path $stageDir, $OutDir | Out-Null

try {
    Write-Host "Building flow-tools for Windows ($Arch, scope=$Scope)..."
    $env:GOOS = 'windows'
    $env:GOARCH = $Arch
    $env:CGO_ENABLED = '0'

    foreach ($tool in @('ssis2flow', 'crypto_tool', 'db_importer')) {
        $outExe = Join-Path $stageDir "$tool.exe"
        Write-Host "  -> $tool.exe"
        $buildArgs = @('build', '-o', $outExe)
        if ($tool -eq 'db_importer') {
            $ldflags = @(
                '-s', '-w',
                "-X main.DefaultSchema=$Schema",
                "-X main.DefaultPipelineTable=$PipelineTable",
                "-X main.DefaultOptionsTable=$OptionsTable",
                "-X main.DefaultConfigTable=$ConfigTable"
            ) -join ' '
            $buildArgs += @('-ldflags', $ldflags)
        }
        else {
            $buildArgs += @('-ldflags', '-s -w')
        }
        $buildArgs += "./cmd/$tool"

        Push-Location $repoRoot
        try {
            & go @buildArgs
            if ($LASTEXITCODE -ne 0) {
                throw "Failed to build $tool"
            }
        }
        finally {
            Pop-Location
        }
    }

    if (Test-Path (Join-Path $repoRoot 'README.md')) {
        Copy-Item (Join-Path $repoRoot 'README.md') (Join-Path $stageDir 'README.md')
    }

    $zipPath = Join-Path $OutDir "flow-tools-$Version-windows-$Arch.zip"
    if (Test-Path $zipPath) { Remove-Item $zipPath -Force }
    Compress-Archive -Path (Join-Path $stageDir '*') -DestinationPath $zipPath
    Write-Host "Created Windows ZIP: $zipPath"

    $wix = Get-Command wix -ErrorAction SilentlyContinue
    if ($wix) {
        $wixArch = if ($Arch -eq 'arm64') { 'arm64' } elseif ($Arch -eq '386' -or $Arch -eq 'x86') { 'x86' } else { 'x64' }
        $scopeSuffix = if ($Scope -eq 'perUser') { '-user' } else { '' }
        $msiPath = Join-Path $OutDir "flow-tools-$Version-windows-$Arch$scopeSuffix.msi"
        $wxsPath = Join-Path $pkgDir 'windows/flow-tools.wxs'
        & $wix.Source build $wxsPath `
            -arch $wixArch `
            -d "Version=$Version" `
            -d "StageDir=$stageDir" `
            -d "InstallScope=$Scope" `
            -o $msiPath
        if ($LASTEXITCODE -ne 0) {
            throw "WiX MSI build failed"
        }
        Write-Host "Created Windows MSI ($Scope, $wixArch): $msiPath"
    }
    else {
        Write-Host "WiX Toolset v4 ('wix') not found; skipped MSI generation."
    }
}
finally {
    if (Test-Path $stageDir) { Remove-Item $stageDir -Recurse -Force }
}
 