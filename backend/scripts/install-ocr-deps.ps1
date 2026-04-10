param(
    [switch]$SkipDocTools
)

$ErrorActionPreference = "Stop"

function Test-CommandExists {
    param([string]$Name)
    return $null -ne (Get-Command $Name -ErrorAction SilentlyContinue)
}

function Install-WithWinget {
    param(
        [string]$Id,
        [string]$Label
    )
    Write-Host "[install] $Label ($Id) ..."
    winget install --id $Id -e --accept-source-agreements --accept-package-agreements --silent
}

if (-not (Test-CommandExists "winget")) {
    throw "winget 不可用，请先安装 App Installer，或手动安装依赖。"
}

Install-WithWinget -Id "tesseract-ocr.tesseract" -Label "Tesseract OCR"
Install-WithWinget -Id "oschwartz10612.Poppler" -Label "Poppler (pdftoppm)"

if (-not $SkipDocTools) {
    if (Test-CommandExists "choco") {
        Write-Host "[install] antiword/catdoc via choco ..."
        choco install antiword catdoc -y
    } else {
        Write-Host "[warn] 未检测到 choco，已跳过 antiword/catdoc。"
    }
}

Write-Host "[check] validating commands ..."
$commands = @("tesseract", "pdftoppm")
if (-not $SkipDocTools) {
    $commands += @("antiword", "catdoc")
}

foreach ($cmd in $commands) {
    if (Test-CommandExists $cmd) {
        $path = (Get-Command $cmd).Source
        Write-Host "[ok] $cmd => $path"
    } else {
        Write-Host "[missing] $cmd"
    }
}

Write-Host ""
Write-Host "建议设置 OCR 语言环境变量："
Write-Host '  setx OCR_LANG "eng+chi_sim"'
Write-Host ""
Write-Host "安装完成后请重新打开终端再启动后端。"
