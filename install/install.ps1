# triagem installer for Windows. No administrator rights.
#
# Two ways to use it:
#   1. downloaded package: extract the .zip and double-click install.cmd
#   2. straight from the URL: $env:TRIAGEM_URL='<url>'; irm <url>/install.ps1 | iex
#      (downloads the package and checks its SHA256 before installing)
#
# Effect: CHANGES THE LOCAL MACHINE. Copies triagem.exe and kubectl-triagem.exe to
# %LOCALAPPDATA%\Programs\triagem, removes the "downloaded from the internet" mark
# (SmartScreen) and adds the folder to the user PATH.
# Remove: install.cmd -Uninstall   (or install.ps1 -Uninstall)
#
# Messages are in English, or in Portuguese with the same rule as the CLI:
# TRIAGEM_LANG, LC_ALL, LC_MESSAGES or LANG, then the Windows UI language.
# This file stays ASCII: Windows PowerShell 5.1 reads a script without a BOM as
# ANSI, so the Portuguese texts have no accents.
param([switch]$Uninstall)
$ErrorActionPreference = 'Stop'

$dest = if ($env:TRIAGEM_INSTALL_DIR) { $env:TRIAGEM_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\triagem' }
$url = if ($env:TRIAGEM_URL) { $env:TRIAGEM_URL } else { '@DIST_URL@' }
if ($url -like '@*@') { $url = '' }

$lang = @($env:TRIAGEM_LANG, $env:LC_ALL, $env:LC_MESSAGES, $env:LANG) | Where-Object { $_ } | Select-Object -First 1
if (-not $lang) { $lang = (Get-UICulture).Name }
$script:usePt = $lang -match '^pt([_.@-]|$)'

# T <english> [<portuguese>]: returns the text in the chosen language.
function T([string]$en, [string]$pt) { if ($script:usePt -and $pt) { $pt } else { $en } }
function Say([string]$en, [string]$pt) { Write-Host (T $en $pt) }

function Get-UserPath { [Environment]::GetEnvironmentVariable('Path', 'User') }
function Set-UserPath($v) { [Environment]::SetEnvironmentVariable('Path', $v, 'User') }

if ($Uninstall) {
    if (Test-Path $dest) { Remove-Item -Recurse -Force $dest }
    $p = (Get-UserPath) -split ';' | Where-Object { $_ -and $_ -ne $dest }
    Set-UserPath ($p -join ';')
    Say "triagem removed from $dest and from the user PATH." "triagem removida de $dest e do PATH do usuario."
    return
}

$tmp = Join-Path ([IO.Path]::GetTempPath()) ("triagem-" + [guid]::NewGuid())
New-Item -ItemType Directory -Force $tmp | Out-Null
try {
    $here = if ($PSScriptRoot) { $PSScriptRoot } else { '' }
    if ($here -and (Test-Path (Join-Path $here 'triagem.exe'))) {
        $src = Join-Path $here 'triagem.exe'
        Say "installing from the package in $here" "instalando a partir do pacote em $here"
    } elseif ($url) {
        Say "downloading from $url" "baixando de $url"
        $ProgressPreference = 'SilentlyContinue'
        Invoke-WebRequest "$url/SHA256SUMS" -OutFile "$tmp\SHA256SUMS" -UseBasicParsing
        $line = Get-Content "$tmp\SHA256SUMS" | Where-Object { $_ -match '_windows_amd64\.zip$' } | Select-Object -Last 1
        if (-not $line) { throw (T "there is no windows_amd64 package at $url" "nao ha pacote windows_amd64 em $url") }
        $expected, $file = $line -split '\s+', 2
        Invoke-WebRequest "$url/$file" -OutFile "$tmp\$file" -UseBasicParsing
        $got = (Get-FileHash "$tmp\$file" -Algorithm SHA256).Hash
        if ($got -ne $expected) {
            throw (T "SHA256 does not match for $file; nothing was installed" "SHA256 nao confere para $file; nada foi instalado")
        }
        Say "SHA256 checked: $file" "SHA256 conferido: $file"
        Expand-Archive "$tmp\$file" -DestinationPath "$tmp\package" -Force
        $src = Join-Path "$tmp\package" (Join-Path ($file -replace '\.zip$', '') 'triagem.exe')
        if (-not (Test-Path $src)) { throw (T "package $file does not have the expected binary" "pacote $file sem o binario esperado") }
    } else {
        throw (T "found neither triagem.exe next to the installer nor TRIAGEM_URL. Extract the .zip and run install.cmd from inside the extracted folder." `
                 "nao achei triagem.exe ao lado do instalador nem TRIAGEM_URL. Extraia o .zip e rode install.cmd de dentro da pasta extraida.")
    }

    New-Item -ItemType Directory -Force $dest | Out-Null
    Copy-Item $src (Join-Path $dest 'triagem.exe') -Force
    Copy-Item $src (Join-Path $dest 'kubectl-triagem.exe') -Force
    # Unsigned binary: without this, SmartScreen blocks the first run.
    # The SHA256 (URL mode) was already checked; it applies only to the .exe files in this folder.
    if (Get-Command Unblock-File -ErrorAction SilentlyContinue) {
        Get-ChildItem $dest -Filter *.exe | Unblock-File
        Say "Windows: removed the 'downloaded from the internet' mark from the .exe files in $dest only (unsigned binary)" `
            "Windows: removi a marca de 'baixado da internet' so dos .exe em $dest (binario nao assinado)"
    }

    # --lang en: an invalid TRIAGEM_LANG must not look like a binary that does not run.
    $version = & (Join-Path $dest 'triagem.exe') --lang en version
    Say "triagem $version installed in $dest (also as: kubectl triagem)" "triagem $version instalada em $dest (tambem como: kubectl triagem)"

    $p = (Get-UserPath) -split ';' | Where-Object { $_ }
    if ($p -notcontains $dest) {
        Set-UserPath ((@($p) + $dest) -join ';')
        Say "user PATH: added $dest" "PATH do usuario: acrescentei $dest"
    }
    if (($env:Path -split ';') -notcontains $dest) { $env:Path = "$env:Path;$dest" }

    Write-Host ""
    Say "Open a new terminal and run:" "Abra um terminal novo e rode:"
    Say "  triagem doctor --context <cluster>     # checks access; changes nothing" `
        "  triagem doctor --context <cluster>     # confere acesso, nao altera nada"
} finally {
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}
