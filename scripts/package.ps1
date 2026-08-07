param(
    [ValidateSet("amd64", "arm64")]
    [string]$Arch = "amd64",
    [ValidateSet("0", "1")]
    [string]$CgoEnabled = "1",
    # Default: read internal/meta/version.txt. Pass -Version only to override temporarily.
    [ValidatePattern('^$|^\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?$')]
    [string]$Version = "",
    [switch]$Clean
)

$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$RootDir = Split-Path -Parent $ScriptDir
$BuildDir = Join-Path $RootDir "build"
$WindowsBuildDir = Join-Path $BuildDir "windows"
$BinDir = Join-Path $RootDir "bin"
$VersionFile = Join-Path $RootDir "internal\meta\version.txt"
$BuildDate = Get-Date -Format "yyyyMMdd"
$IconSource = Join-Path $RootDir "internal\assets\icon.png"
$AppIconPng = Join-Path $BuildDir "appicon.png"
$IconIco = Join-Path $WindowsBuildDir "icon.ico"
$Manifest = Join-Path $WindowsBuildDir "wails.exe.manifest"
$InfoJson = Join-Path $WindowsBuildDir "info.json"
$InfoGeneratedJson = Join-Path $WindowsBuildDir "info.generated.json"
$SysoPath = Join-Path $RootDir "cmd\\shirashi\\wails_windows_$Arch.syso"
$LegacyRootSysoPath = Join-Path $RootDir "wails_windows_$Arch.syso"
$WailsCLI = "github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-alpha.89"

function Get-AppVersion {
    param([Parameter(Mandatory = $true)][string]$Path)
    if (-not (Test-Path -LiteralPath $Path)) {
        throw "Missing version file: $Path"
    }
    $raw = (Get-Content -LiteralPath $Path -Raw -Encoding UTF8).Trim()
    if ($raw -notmatch '^\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?$') {
        throw "Invalid version in ${Path}: '$raw'"
    }
    return $raw
}

function Invoke-Step {
    param(
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][scriptblock]$Action
    )
    Write-Host "==> $Name" -ForegroundColor Cyan
    & $Action
}

if ([string]::IsNullOrWhiteSpace($Version)) {
    $Version = Get-AppVersion -Path $VersionFile
}
$ArtifactName = "shirashi_note-$Version-$BuildDate"
$ExePath = Join-Path $BinDir "$ArtifactName.exe"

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

    $versionSource = "internal/meta/version.txt"
    if ($PSBoundParameters.ContainsKey("Version") -and -not [string]::IsNullOrWhiteSpace($PSBoundParameters["Version"])) {
        $versionSource = "-Version override"
    }
    Write-Host "Version: $Version (source: $versionSource)" -ForegroundColor DarkGray

    if ($Clean) {
        Invoke-Step "Clean old artifacts" {
            Get-ChildItem -LiteralPath $BinDir -Filter "shirashi_note-*.exe" -File -ErrorAction SilentlyContinue | Remove-Item -Force
            Remove-Item $SysoPath -Force -ErrorAction SilentlyContinue
            Remove-Item $LegacyRootSysoPath -Force -ErrorAction SilentlyContinue
            Remove-Item $IconIco -Force -ErrorAction SilentlyContinue
            Remove-Item $AppIconPng -Force -ErrorAction SilentlyContinue
            Remove-Item $InfoGeneratedJson -Force -ErrorAction SilentlyContinue
        }
    }

    Invoke-Step "Prepare icon source PNG" {
        Copy-Item $IconSource $AppIconPng -Force
    }

    Invoke-Step "Generate Windows ICO" {
        go run $WailsCLI generate icons -input $AppIconPng -windowsfilename $IconIco
    }

    Invoke-Step "Sync Windows version info from meta" {
        $json = Get-Content -LiteralPath $InfoJson -Raw -Encoding UTF8
        $json = [regex]::Replace($json, '"file_version"\s*:\s*"[^"]*"', "`"file_version`": `"$Version`"")
        $json = [regex]::Replace($json, '"ProductVersion"\s*:\s*"[^"]*"', "`"ProductVersion`": `"$Version`"")
        [System.IO.File]::WriteAllText($InfoGeneratedJson, $json.TrimEnd() + [Environment]::NewLine)
    }

    Invoke-Step "Generate Windows syso resources" {
        go run $WailsCLI generate syso -arch $Arch -icon $IconIco -manifest $Manifest -info $InfoGeneratedJson -out $SysoPath
    }

    # BuildDate injected here; Version comes from internal/meta/version.txt
    $LdFlags = "-w -s -H windowsgui -X vanilla.xin/shirashi/internal/meta.Version=$Version -X vanilla.xin/shirashi/internal/meta.BuildDate=$BuildDate"
    Invoke-Step "Build executable" {
        $env:GOOS = "windows"
        $env:GOARCH = $Arch
        $env:CGO_ENABLED = $CgoEnabled
        go build -tags "release,production" -trimpath -buildvcs=false -ldflags $LdFlags -o $ExePath ./cmd/shirashi
    }

    Write-Host ""
    Write-Host "Packaging completed:" -ForegroundColor Green
    Write-Host "  Version: $Version"
    Write-Host "  EXE: $ExePath"
    Write-Host "  SYSO: $SysoPath"
    Write-Host "  ICON: $IconIco"
}
finally {
    Pop-Location
}