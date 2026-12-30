<#
Builds a windowtest-tagged desktop binary and runs the desktop E2E against its
real Wails window: Playwright attaches over a loopback WebView2 debugging port,
so the embedded production assets, the real Wails runtime and the real Go
bindings are exercised (not the headless HTTP bridge).

This is a local verification harness, not a CI job: it opens a visible window
and uses a test-only Go build tag. The production `wails3 build` does not set
`windowtest`, so it never enables the WebView2 debugging port.

Run from the repository root after building apps/desktop/frontend/dist:

  powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\desktop-window-e2e.ps1

Outputs apps/desktop/docs/r1-real-window-e2e-results.json and
apps/desktop/docs/screenshots/real-window/r1-*.png.
#>
param(
  [int]$Port = 19222,
  [switch]$SkipBuild
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$desktopDir = Join-Path $root "apps/desktop"
$e2eDir = Join-Path $desktopDir "e2e"
$docsDir = Join-Path $desktopDir "docs"
$shotDir = Join-Path $docsDir "screenshots/real-window"
$resultPath = Join-Path $docsDir "r1-real-window-e2e-results.json"
$scratchDir = Join-Path $desktopDir ".tmp/window-e2e"
$testExe = Join-Path $scratchDir "mingli-desktop-windowtest.exe"
$dbPath = Join-Path $scratchDir "desktop.db"
$webviewDir = Join-Path $scratchDir "webview2"
$appOut = Join-Path $scratchDir "app.out.log"
$appErr = Join-Path $scratchDir "app.err.log"

if ($Port -lt 1 -or $Port -gt 65535) {
  throw "Port must be between 1 and 65535."
}
if (-not (Test-Path -LiteralPath (Join-Path $desktopDir "frontend/dist/index.html"))) {
  throw "apps/desktop/frontend/dist is missing; build the desktop frontend first (wails3 build from apps/desktop)."
}
$go = (Get-Command go -ErrorAction Stop).Source
$node = (Get-Command node -ErrorAction Stop).Source

New-Item -ItemType Directory -Force -Path $scratchDir, $shotDir | Out-Null
if (-not (Test-Path -LiteralPath (Join-Path $e2eDir "node_modules/playwright-core"))) {
  Write-Host "Installing desktop E2E Node dependencies..."
  & npm ci --prefix $e2eDir --no-audit --no-fund
  if ($LASTEXITCODE -ne 0) {
    throw "npm ci failed for apps/desktop/e2e (exit $LASTEXITCODE)."
  }
}

# Only the test binary is stopped; the production app and its data are untouched.
Get-Process -Name "mingli-desktop-windowtest" -ErrorAction SilentlyContinue |
  ForEach-Object { & taskkill.exe /PID $_.Id /T /F 2>$null | Out-Null }
Start-Sleep -Milliseconds 500

foreach ($file in @($dbPath, "$dbPath-wal", "$dbPath-shm", $resultPath, $appOut, $appErr)) {
  Remove-Item -LiteralPath $file -Force -ErrorAction SilentlyContinue
}
if (Test-Path -LiteralPath $webviewDir) {
  Remove-Item -LiteralPath $webviewDir -Recurse -Force
}
Get-ChildItem -LiteralPath $shotDir -Filter "r1-*.png" -File -ErrorAction SilentlyContinue |
  Remove-Item -Force -ErrorAction SilentlyContinue

if (-not $SkipBuild) {
  Write-Host "Building windowtest desktop binary..."
  Push-Location $desktopDir
  try {
    & $go build -tags "production windowtest" -trimpath -buildvcs=false `
      -ldflags="-w -s -H windowsgui" -o $testExe .
    $buildExit = $LASTEXITCODE
  } finally {
    Pop-Location
  }
  if ($buildExit -ne 0) {
    throw "go build -tags 'production windowtest' failed (exit $buildExit)."
  }
} elseif (-not (Test-Path -LiteralPath $testExe)) {
  throw "Window test binary is missing at $testExe; run without -SkipBuild."
}
if (-not (Test-Path -LiteralPath $testExe)) {
  throw "Window test binary was not produced at $testExe."
}

$env:MINGLI_DESKTOP_DB = $dbPath
$env:MINGLI_DESKTOP_WEBVIEW_DIR = $webviewDir
# Explicit synthetic test key; the run uses an isolated database under .tmp.
$env:MINGLI_DESKTOP_ENCRYPTION_KEY = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
$env:MINGLI_DESKTOP_WINDOW_E2E_PORT = "$Port"
$env:MINGLI_DESKTOP_E2E_BASE = "http://wails.localhost"
$env:MINGLI_DESKTOP_E2E_CDP = "http://127.0.0.1:$Port"
$env:MINGLI_DESKTOP_E2E_SHOT_DIR = $shotDir
$env:MINGLI_DESKTOP_E2E_RESULT = $resultPath
Remove-Item Env:MINGLI_DESKTOP_E2E_PACKAGE_URL -ErrorAction SilentlyContinue

$app = $null
$exitCode = 1
try {
  Write-Host "Starting real desktop window (WebView2 debugging port $Port)..."
  $app = Start-Process -FilePath $testExe -PassThru -RedirectStandardOutput $appOut -RedirectStandardError $appErr

  $ready = $false
  $deadline = (Get-Date).AddSeconds(60)
  while ((Get-Date) -lt $deadline) {
    $app.Refresh()
    if ($app.HasExited) {
      break
    }
    try {
      $response = Invoke-WebRequest -Uri "http://127.0.0.1:$Port/json/version" -UseBasicParsing -TimeoutSec 2
      if ($response.StatusCode -eq 200) {
        $ready = $true
        break
      }
    } catch {
      Start-Sleep -Milliseconds 500
    }
  }
  if (-not $ready) {
    throw "Real desktop WebView2 debugging endpoint was not ready at http://127.0.0.1:$Port within 60s."
  }
  $app.Refresh()
  Write-Host "Real window is ready: title=$($app.MainWindowTitle)"

  Push-Location $e2eDir
  try {
    & $node "run-e2e.mjs"
    $exitCode = $LASTEXITCODE
  } finally {
    Pop-Location
  }

  if ($exitCode -eq 0) {
    if (-not (Test-Path -LiteralPath $resultPath)) {
      Write-Host "Window E2E exited 0 but $resultPath was not written."
      $exitCode = 1
    } else {
      $report = Get-Content -LiteralPath $resultPath -Raw -Encoding UTF8 | ConvertFrom-Json
      if ($report.mode -ne "real-window-webview2") {
        Write-Host "Window E2E report has unexpected mode '$($report.mode)'."
        $exitCode = 1
      } elseif (-not $report.ok) {
        Write-Host "Window E2E report is not ok ($($report.passed)/$($report.total))."
        $exitCode = 1
      } else {
        Write-Host "Window E2E report: $($report.passed)/$($report.total) checks passed (mode=$($report.mode))."
      }
    }
  }
} catch {
  Write-Host "Window E2E failed: $_"
  $exitCode = 1
} finally {
  if ($null -ne $app) {
    $app.Refresh()
    if (-not $app.HasExited) {
      & taskkill.exe /PID $app.Id /T /F 2>$null | Out-Null
    }
  }
  Start-Sleep -Milliseconds 500
  Write-Host "--- app stderr (tail) ---"
  if (Test-Path -LiteralPath $appErr) {
    Get-Content -LiteralPath $appErr -Tail 20 -Encoding UTF8 -ErrorAction SilentlyContinue
  }
  Write-Host "--- app stdout (tail) ---"
  if (Test-Path -LiteralPath $appOut) {
    Get-Content -LiteralPath $appOut -Tail 20 -Encoding UTF8 -ErrorAction SilentlyContinue
  }
}

exit $exitCode
