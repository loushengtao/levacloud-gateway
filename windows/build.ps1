# Build only: no tests, signing, publishing or changes to a developer's profile.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$out = Join-Path $root 'dist/windows-x64'
$temp = Join-Path ([IO.Path]::GetTempPath()) ('pigeon-package-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force $temp | Out-Null
$oldOS, $oldArch, $oldCGO = $env:GOOS, $env:GOARCH, $env:CGO_ENABLED
Push-Location $root
try {
    $managed = Join-Path $temp 'managed'
    $package = Join-Path $temp 'package'
    New-Item -ItemType Directory $package | Out-Null
    dotnet build windows/Pigeon.csproj -c Release --nologo -o $managed
    if ($LASTEXITCODE -ne 0) { throw 'Failed to compile the Windows desktop host.' }
    foreach ($file in @('Pigeon.exe','Microsoft.Web.WebView2.Core.dll','Microsoft.Web.WebView2.WinForms.dll')) {
        Copy-Item (Join-Path $managed $file) $package
    }
    if (Test-Path (Join-Path $managed 'Pigeon.exe.config')) { Copy-Item (Join-Path $managed 'Pigeon.exe.config') $package }
    $env:GOOS = 'windows'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
    go build -trimpath -o (Join-Path $package 'pigeon-cli.exe') .
    if ($LASTEXITCODE -ne 0) { throw 'Failed to compile the Windows gateway.' }
    $nugetPath = if ($env:NUGET_PACKAGES) { $env:NUGET_PACKAGES } else { Join-Path $env:USERPROFILE '.nuget/packages' }
    $sdkVersion = ([xml](Get-Content windows/Pigeon.csproj -Raw)).Project.ItemGroup.PackageReference |
        Where-Object { $_.Include -eq 'Microsoft.Web.WebView2' } | Select-Object -ExpandProperty Version
    $sdk = Join-Path $nugetPath "microsoft.web.webview2/$sdkVersion"
    $loader = Join-Path $sdk 'runtimes/win-x64/native/WebView2Loader.dll'
    $runtime = Join-Path $package 'runtimes/win-x64/native'
    New-Item -ItemType Directory -Force $runtime | Out-Null
    Copy-Item $loader $runtime
    Copy-Item $loader $package
    $licenses = Join-Path $package 'licenses'
    New-Item -ItemType Directory $licenses | Out-Null
    Copy-Item LICENSE.magpie $licenses
    Get-ChildItem -Path $sdk -File | Where-Object { $_.Name -match '(?i)(license|notice|redist)'} |
        Copy-Item -Destination $licenses
    $sysVersion = go list -m -f '{{.Version}}' golang.org/x/sys
    Copy-Item (Join-Path (go env GOMODCACHE) "golang.org/x/sys@$sysVersion/LICENSE") (Join-Path $licenses 'Go-x-sys.txt')
    Copy-Item windows/README.md $package
    New-Item -ItemType Directory -Force (Split-Path $out) | Out-Null
    if (Test-Path $out) { Remove-Item -Recurse -Force -LiteralPath $out }
    Move-Item $package $out
    Compress-Archive -Path "$out/*" -DestinationPath (Join-Path $root 'dist/Pigeon-Windows-x64.zip') -Force
    Write-Host "Windows package: $root/dist/Pigeon-Windows-x64.zip"
} finally {
    $env:GOOS = $oldOS; $env:GOARCH = $oldArch; $env:CGO_ENABLED = $oldCGO
    Pop-Location
    Remove-Item -LiteralPath $temp -Recurse -Force
}
