<#
Starts the e2e-tagged Go bridge for the desktop workbench, runs the headless
Edge E2E against it, and always tears the bridge process tree down again.

Reproduce from the repository root (requires Node, Go, Microsoft Edge and an
existing apps/desktop/frontend/dist build, e.g. after `wails3 build`):

  pwsh scripts/desktop-e2e.ps1

Outputs apps/desktop/docs/r1-e2e-results.json plus r1-*.png screenshots.
#>
param(
  [int]$Port = 18765,
  [switch]$SkipNpmInstall
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$desktopDir = Join-Path $root "apps/desktop"
$e2eDir = Join-Path $desktopDir "e2e"
$docsDir = Join-Path $desktopDir "docs"
$shotDir = Join-Path $docsDir "screenshots"
$resultPath = Join-Path $docsDir "r1-e2e-results.json"
$scratchDir = Join-Path $e2eDir ".tmp"
$dbPath = Join-Path $scratchDir "run-e2e.db"
$bridgeOut = Join-Path $scratchDir "bridge.out.log"
$bridgeErr = Join-Path $scratchDir "bridge.err.log"
$base = "http://127.0.0.1:$Port"

if ($Port -lt 1 -or $Port -gt 65535) {
  throw "Port must be between 1 and 65535."
}
if (-not (Test-Path -LiteralPath (Join-Path $desktopDir "frontend/dist/index.html"))) {
  throw "apps/desktop/frontend/dist is missing; build the desktop frontend first (wails3 build from apps/desktop)."
}
$go = (Get-Command go -ErrorAction Stop).Source
$node = (Get-Command node -ErrorAction Stop).Source

New-Item -ItemType Directory -Force -Path $scratchDir, $shotDir | Out-Null
if (-not $SkipNpmInstall -and -not (Test-Path -LiteralPath (Join-Path $e2eDir "node_modules/playwright-core"))) {
  Write-Host "Installing desktop E2E Node dependencies..."
  & npm ci --prefix $e2eDir --no-audit --no-fund
  if ($LASTEXITCODE -ne 0) {
    throw "npm ci failed for apps/desktop/e2e (exit $LASTEXITCODE)."
  }
}

# Always start from a clean database and clean evidence so a failed run cannot
# inherit a previous success.
foreach ($file in @($dbPath, "$dbPath-wal", "$dbPath-shm")) {
  Remove-Item -LiteralPath $file -Force -ErrorAction SilentlyContinue
}
Remove-Item -LiteralPath $resultPath -Force -ErrorAction SilentlyContinue
foreach ($file in @($bridgeOut, $bridgeErr)) {
  Remove-Item -LiteralPath $file -Force -ErrorAction SilentlyContinue
}
Get-ChildItem -LiteralPath $shotDir -Filter "r1-*.png" -File -ErrorAction SilentlyContinue |
  Remove-Item -Force -ErrorAction SilentlyContinue

$env:MINGLI_DESKTOP_E2E_BRIDGE = "1"
$env:MINGLI_DESKTOP_E2E_ADDR = "127.0.0.1:$Port"
$env:MINGLI_DESKTOP_DB = $dbPath
# Explicit test key: the run must also cover the "key from environment" path,
# never a committed key or a production database.
$env:MINGLI_DESKTOP_ENCRYPTION_KEY = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
$env:MINGLI_DESKTOP_E2E_BASE = $base

$bridge = $null
$exitCode = 1
try {
  Write-Host "Starting desktop E2E bridge on $base..."
  $bridge = Start-Process -FilePath $go -PassThru -WindowStyle Hidden `
    -ArgumentList @("test", "-tags", "e2e", "-run", "^TestE2EBridge$", "-count=1", "-v") `
    -WorkingDirectory $desktopDir `
    -RedirectStandardOutput $bridgeOut -RedirectStandardError $bridgeErr

  $ready = $false
  $deadline = (Get-Date).AddSeconds(120)
  while ((Get-Date) -lt $deadline) {
    $bridge.Refresh()
    if ($bridge.HasExited) {
      break
    }
    try {
      $response = Invoke-WebRequest -Uri "$base/" -UseBasicParsing -TimeoutSec 2
      if ($response.StatusCode -eq 200) {
        $ready = $true
        break
      }
    } catch {
      Start-Sleep -Milliseconds 500
    }
  }
  if (-not $ready) {
    throw "Desktop E2E bridge did not become ready at $base within 120s."
  }
  Write-Host "Desktop E2E bridge is ready."

  Push-Location $e2eDir
  try {
    & $node "run-e2e.mjs"
    $exitCode = $LASTEXITCODE
  } finally {
    Pop-Location
  }

  if ($exitCode -eq 0) {
    if (-not (Test-Path -LiteralPath $resultPath)) {
      Write-Host "Desktop E2E exited 0 but $resultPath was not written."
      $exitCode = 1
    } else {
      $report = Get-Content -LiteralPath $resultPath -Raw -Encoding UTF8 | ConvertFrom-Json
      if (-not $report.ok) {
        Write-Host "Desktop E2E report is not ok ($($report.passed)/$($report.total))."
        $exitCode = 1
      } else {
        Write-Host "Desktop E2E report: $($report.passed)/$($report.total) checks passed."
      }
    }
  }
} catch {
  Write-Host "Desktop E2E failed: $_"
  $exitCode = 1
} finally {
  if ($null -ne $bridge) {
    $bridge.Refresh()
    if (-not $bridge.HasExited) {
      & taskkill.exe /PID $bridge.Id /T /F 2>$null | Out-Null
    }
  }
  Write-Host "--- bridge stderr (tail) ---"
  if (Test-Path -LiteralPath $bridgeErr) {
    Get-Content -LiteralPath $bridgeErr -Tail 20 -Encoding UTF8 -ErrorAction SilentlyContinue
  }
  Write-Host "--- bridge stdout (tail) ---"
  if (Test-Path -LiteralPath $bridgeOut) {
    Get-Content -LiteralPath $bridgeOut -Tail 20 -Encoding UTF8 -ErrorAction SilentlyContinue
  }
}

exit $exitCode
