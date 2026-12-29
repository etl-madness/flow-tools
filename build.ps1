param(
    [string]$Schema = 'dbo',
    [string]$PipelineTable = 'flow_pipeline_content',
    [string]$OptionsTable = 'flow_options_content',
    [string]$ConfigTable = 'flow_config_content'
)

$ErrorActionPreference = 'Stop'
$outDir = Join-Path $PSScriptRoot 'bin'
New-Item -ItemType Directory -Force -Path $outDir | Out-Null

$tools = @('ssis2flow', 'crypto_tool', 'db_importer')
foreach ($tool in $tools) {
    $out = Join-Path $outDir "$tool.exe"
    Write-Host "Building $tool -> $out"

    $buildArgs = @('build', '-o', $out)
    if ($tool -eq 'db_importer') {
        $ldflags = @(
            "-X main.DefaultSchema=$Schema",
            "-X main.DefaultPipelineTable=$PipelineTable",
            "-X main.DefaultOptionsTable=$OptionsTable",
            "-X main.DefaultConfigTable=$ConfigTable"
        ) -join ' '
        $buildArgs += @('-ldflags', $ldflags)
        Write-Host "  db_importer overrides: schema='$Schema', pipeline='$PipelineTable', options='$OptionsTable', config='$ConfigTable'"
    }
    $buildArgs += "./cmd/$tool"

    & go @buildArgs
    if ($LASTEXITCODE -ne 0) {
        throw "Failed to build $tool"
    }
}
Write-Host "All flow-tools built successfully."