param(
    [string]$GinUrl = "http://localhost:8080/ping",
    [string]$FastApiUrl = "http://localhost:8000/ping"
)

if (-not (Get-Command wrk -ErrorAction SilentlyContinue)) {
    Write-Host "wrk not found. Install it or use ab."
    exit 1
}

Write-Host "Gin: $GinUrl"
wrk -t4 -c100 -d15s $GinUrl

Write-Host "FastAPI: $FastApiUrl"
wrk -t4 -c100 -d15s $FastApiUrl
