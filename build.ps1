$appName = "goup-msi"
$outDir = "dist"
$archs = @("amd64", "386", "arm64")

New-Item -ItemType Directory -Force -Path $outDir | Out-Null

foreach ($arch in $archs) {
    $env:GOOS = "windows"
    $env:GOARCH = $arch
    $exeName = "$appName-windows-$arch.exe"
    $exePath = "$outDir\$exeName"
    $zipPath = "$outDir\$appName-windows-$arch.zip"

    Write-Host "Building $exeName..."
    go build -ldflags="-s -w" -o $exePath .

    if ($LASTEXITCODE -eq 0) {
        Compress-Archive -Path $exePath -DestinationPath $zipPath -Force
        Remove-Item $exePath
        Write-Host "Done: $zipPath" -ForegroundColor Green
    }
}

Remove-Item Env:GOOS, Env:GOARCH
