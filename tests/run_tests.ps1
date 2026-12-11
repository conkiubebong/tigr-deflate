# Run the tigr-deflate tests from a clean checkout.
#
#   powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1 [-Daomai PATH] [-Differential] [-Rust]
#
# Needs a sibling checkout of tigr-bytesutil (or installed modules on the DaoMai path).
# -Differential also builds the Go reference (go on PATH) and compares both directions on a 35-file corpus
# at levels 0-9. -Rust adds the Rust reference over the C zlib library (cargo on PATH, a C compiler for libz-sys).
param([string]$Daomai = $(if ($env:DAOMAI) { $env:DAOMAI } else { 'daomai' }), [switch]$Differential, [switch]$Rust)
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
$work = Join-Path ([IO.Path]::GetTempPath()) 'tigr-deflate-tests'
New-Item -ItemType Directory -Force $work | Out-Null
$paths = @('--path', $root)
foreach ($sibling in 'tigr-bytesutil') {
    $dir = Join-Path (Split-Path $root -Parent) $sibling
    if (Test-Path $dir) { $paths += @('--path', $dir, '--path', (Join-Path $dir 'bytes_utils\exports')) }
}
$exe = if ($IsLinux) { '' } else { '.exe' }
function Build-Run([string]$Source, [string[]]$Arguments = @()) {
    $out = Join-Path $work ([IO.Path]::GetFileNameWithoutExtension($Source) + $exe)
    & $Daomai build (Join-Path $root $Source) @paths --release -o $out
    if ($LASTEXITCODE -ne 0) { throw "build failed: $Source" }
    & $out @Arguments
    if ($LASTEXITCODE -ne 0) { throw "test failed: $Source" }
}
Build-Run 'tests\test_deflate.tg'
Build-Run 'tests\prefix.tg'
if ($Differential -or $Rust) {
    $corpus = Join-Path $work 'corpus'
    $zref = Join-Path $work ('zref-go' + $exe)
    Push-Location (Join-Path $root 'tests\reference\go\zref'); go build -o $zref .; Pop-Location
    & $zref corpus $corpus
    & $zref ref $corpus (Join-Path $work 'ref-go')
    Build-Run 'tests\differential.tg' @('decode', $corpus, (Join-Path $work 'ref-go'))
    $ours = Join-Path $work 'ours'
    New-Item -ItemType Directory -Force $ours | Out-Null
    Build-Run 'tests\differential.tg' @('encode', $corpus, $ours)
    & $zref check $corpus $ours (Join-Path $work 'ref-go') | Select-Object -Last 1
    if ($LASTEXITCODE -ne 0) { throw 'Go could not decode Tigr output' }
    if ($Rust) {
        Push-Location (Join-Path $root 'tests\reference\rust\zref')
        cargo build --release --target-dir (Join-Path $work 'rust-target')
        Pop-Location
        $rz = Join-Path $work ('rust-target\release\zref' + $exe)
        & $rz ref $corpus (Join-Path $work 'ref-rust')
        Build-Run 'tests\differential.tg' @('decode', $corpus, (Join-Path $work 'ref-rust'))
        & $rz check $corpus $ours (Join-Path $work 'ref-rust') | Select-Object -Last 1
        if ($LASTEXITCODE -ne 0) { throw 'zlib could not decode Tigr output' }
    }
}
'all tigr-deflate tests passed'
