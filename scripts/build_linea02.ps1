# Rebuild the Windows and browser distributions from the same source tree.
$ErrorActionPreference = 'Stop'
Push-Location (Split-Path -Parent $PSScriptRoot)
$oldOS, $oldArch = $env:GOOS, $env:GOARCH
try {
    $out = 'dist/linea02-r3'
    $web = "$out/web"
    $exe = "$out/girlbus-linea02-r3.exe"
    New-Item -ItemType Directory -Force -Path $web | Out-Null
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    go build -trimpath -buildvcs=false -ldflags="-H windowsgui -s -w" -o $exe .
    if ($LASTEXITCODE -ne 0) { throw 'Windows build failed' }
    Copy-Item -LiteralPath 'scripts/LEGGIMI-Linea02.txt' -Destination "$out/LEGGIMI.txt"
    Compress-Archive -LiteralPath @($exe, "$out/LEGGIMI.txt") -DestinationPath "$out/GIRLBUS-Linea02-R3.zip" -Force

    $env:GOOS = 'js'
    $env:GOARCH = 'wasm'
    go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$web/girlbus.wasm" .
    if ($LASTEXITCODE -ne 0) { throw 'WebAssembly build failed' }
    $goRoot = go env GOROOT
    $runtime = "$goRoot/lib/wasm/wasm_exec.js"
    if (!(Test-Path -LiteralPath $runtime)) { $runtime = "$goRoot/misc/wasm/wasm_exec.js" }
    Copy-Item -LiteralPath $runtime -Destination $web
    Copy-Item -LiteralPath 'scripts/index_linea02.html' -Destination "$web/index.html"
    Get-ChildItem -LiteralPath $out, $web -File | Select-Object Name, Length
} finally {
    $env:GOOS, $env:GOARCH = $oldOS, $oldArch
    Pop-Location
}
