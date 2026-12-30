param(
  [string]$BaseUrl = "http://127.0.0.1:8080",
  [string]$Path = "/healthz",
  [int]$Count = 30
)

$ErrorActionPreference = "Stop"
if ($Count -lt 1 -or $Count -gt 1000) {
  throw "Count must be between 1 and 1000."
}

$uri = $BaseUrl.TrimEnd("/") + "/" + $Path.TrimStart("/")
$samples = [System.Collections.Generic.List[double]]::new()
for ($i = 0; $i -lt $Count; $i++) {
  $watch = [System.Diagnostics.Stopwatch]::StartNew()
  $response = Invoke-WebRequest -Uri $uri -UseBasicParsing -TimeoutSec 15
  $watch.Stop()
  if ($response.StatusCode -ne 200) {
    throw "Unexpected status $($response.StatusCode) from $uri"
  }
  $samples.Add($watch.Elapsed.TotalMilliseconds)
}

$ordered = $samples | Sort-Object
$p50Index = [Math]::Floor(($Count - 1) * 0.50)
$p95Index = [Math]::Ceiling(($Count - 1) * 0.95)
$average = ($samples | Measure-Object -Average).Average

[pscustomobject]@{
  target    = $uri
  samples   = $Count
  p50_ms    = [Math]::Round($ordered[$p50Index], 3)
  p95_ms    = [Math]::Round($ordered[$p95Index], 3)
  max_ms    = [Math]::Round($ordered[$Count - 1], 3)
  average_ms = [Math]::Round($average, 3)
  measuredAt = (Get-Date).ToUniversalTime().ToString("o")
} | ConvertTo-Json -Depth 4
