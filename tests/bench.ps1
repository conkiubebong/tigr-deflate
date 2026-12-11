# Compare Tigr, Rust (zlib via flate2) and Go (compress/flate) on one file at several levels.
# Usage: powershell -File tests/bench.ps1 -Tigr <bench.exe> -Rust <zref.exe> -Go <zref-go.exe> -Files a.bin,b.bin [-Levels 1,6,9] (comma separated strings)
param([string]$Tigr, [string]$Rust, [string]$Go, [string]$Files, [string]$Levels = "1,6,9")
foreach ($file in ($Files -split ',')) {
    foreach ($level in ($Levels -split ',')) {
        $t = (& $Tigr $file $level 3) -join ' '
        $r = (& $Rust bench $file $level 10) -join ' '
        $g = (& $Go bench $file $level 10) -join ' '
        "$(Split-Path $file -Leaf) | $t"
        "$(Split-Path $file -Leaf) | $r"
        "$(Split-Path $file -Leaf) | $g"
    }
}
