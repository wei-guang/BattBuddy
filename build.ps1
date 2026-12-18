$ErrorActionPreference = 'Stop'
Push-Location -LiteralPath $PSScriptRoot
try {
    go test -count=1 ./...
    if ($LASTEXITCODE -ne 0) { throw 'Tests failed' }

    go vet ./...
    if ($LASTEXITCODE -ne 0) { throw 'go vet failed' }

    $version = go list -m -f '{{.Version}}' github.com/egoist/mygo
    if ($LASTEXITCODE -ne 0) { throw 'MyGo version unavailable' }
    go run "github.com/egoist/mygo/cmd/mygo@$version" build -platform windows/amd64 -skip-installer
    if ($LASTEXITCODE -ne 0) { throw 'MyGo build failed' }

    $release = 'dist/windows-amd64'
    $files = @("$release/BattBuddy.exe", "$release/THIRD-PARTY-NOTICES.txt")
    Compress-Archive -LiteralPath $files -DestinationPath 'dist/BattBuddy-windows-x64.zip' -Force
    Get-FileHash -LiteralPath "$release/BattBuddy.exe" -Algorithm SHA256
} finally {
    Pop-Location
}
