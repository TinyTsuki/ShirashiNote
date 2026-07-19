param(
    [ValidateSet("amd64", "arm64")]
    [string]$Arch = "amd64",
    [ValidateSet("0", "1")]
    [string]$CgoEnabled = "1",
    [ValidatePattern('^\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?$')]
    [string]$Version = "0.1.0",
    [switch]$Clean
)

$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$RootDir = Split-Path -Parent $ScriptDir
$BuildDir = Join-Path $RootDir "build"
$WindowsBuildDir = Join-Path $BuildDir "windows"
$BinDir = Join-Path $RootDir "bin"
$BuildDate = Get-Date -Format "yyyyMMdd"
$ArtifactName = "shirashi_note-$Version-$BuildDate"
$IconSource = Join-Path $RootDir "internal\assets\icon.png"
$AppIconPng = Join-Path $BuildDir "appicon.png"
$IconIco = Join-Path $WindowsBuildDir "icon.ico"
$Manifest = Join-Path $WindowsBuildDir "wails.exe.manifest"
$InfoJson = Join-Path $WindowsBuildDir "info.json"
$SysoPath = Join-Path $RootDir "cmd\\shirashi\\wails_windows_$Arch.syso"
$LegacyRootSysoPath = Join-Path $RootDir "wails_windows_$Arch.syso"
$ExePath = Join-Path $BinDir "$ArtifactName.exe"
$WailsCLI = "github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-alpha.89"

function Invoke-Step {
    param(
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][scriptblock]$Action
    )
    Write-Host "==> $Name" -ForegroundColor Cyan
    & $Action
}

Push-Location $RootDir
try {
    if (-not (Test-Path $WindowsBuildDir)) {
        New-Item -Path $WindowsBuildDir -ItemType Directory -Force | Out-Null
    }
    if (-not (Test-Path $BinDir)) {
        New-Item -Path $BinDir -ItemType Directory -Force | Out-Null
    }
    if (-not (Test-Path $IconSource)) {
        throw "Missing icon source file: $IconSource"
    }
    if (-not (Test-Path $Manifest)) {
        throw "Missing manifest file: $Manifest"
    }
    if (-not (Test-Path $InfoJson)) {
        throw "Missing windows info file: $InfoJson"
    }

    if ($Clean) {
        Invoke-Step "Clean old artifacts" {
            Get-ChildItem -LiteralPath $BinDir -Filter "shirashi_note-*.exe" -File -ErrorAction SilentlyContinue | Remove-Item -Force
            Remove-Item $SysoPath -Force -ErrorAction SilentlyContinue
            Remove-Item $LegacyRootSysoPath -Force -ErrorAction SilentlyContinue
            Remove-Item $IconIco -Force -ErrorAction SilentlyContinue
            Remove-Item $AppIconPng -Force -ErrorAction SilentlyContinue
        }
    }

    Invoke-Step "Prepare icon source PNG" {
        Copy-Item $IconSource $AppIconPng -Force
    }

    Invoke-Step "Generate Windows ICO" {
        go run $WailsCLI generate icons -input $AppIconPng -windowsfilename $IconIco
    }

    Invoke-Step "Generate Windows syso resources" {
        go run $WailsCLI generate syso -arch $Arch -icon $IconIco -manifest $Manifest -info $InfoJson -out $SysoPath
    }

    Invoke-Step "Build executable" {
        $env:GOOS = "windows"
        $env:GOARCH = $Arch
        $env:CGO_ENABLED = $CgoEnabled
        $LinkerMetadata = "-X vanilla.xin/shirashi/internal/meta.Version=$Version -X vanilla.xin/shirashi/internal/meta.BuildDate=$BuildDate"
        go build -tags "release,production" -trimpath -buildvcs=false -ldflags "-w -s -H windowsgui $LinkerMetadata" -o $ExePath ./cmd/shirashi
    }

    Write-Host ""
    Write-Host "Packaging completed:" -ForegroundColor Green
    Write-Host "  EXE: $ExePath"
    Write-Host "  SYSO: $SysoPath"
    Write-Host "  ICON: $IconIco"
}
finally {
    Pop-Location
}
